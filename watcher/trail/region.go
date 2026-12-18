package trail

import (
	"context"
	"math/rand/v2"
	"slices"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudtrail"
	"github.com/aws/aws-sdk-go-v2/service/cloudtrail/types"
)

// region tails one region. Its goroutine makes every request, one at a time,
// and shares them between four kinds of work, in this order:
//
//   - polls, when one is due, for new events
//   - gaps, the stretches of history not yet read: the lookback at the start,
//     and what a poll had to leave
//   - the re-read for late events
//   - replays, the stretches that a rewind asked to be delivered again
//
// The rule that makes it safe for a poll to stop at the first page with
// nothing new: whatever lies below that page has been read, is in a gap, or
// arrived late and will be found by a re-read.
//
// A replay is not unread history. The polls and the re-reads go on above it,
// so a region is as current while it replays as it is without. An event that
// a replay is the first to read says nothing of the ones below it, so it is
// still new to a poll, which reads on. A replay takes the requests that the
// others leave, and one in replayShare of the re-read's, so that it ends in a
// region that leaves none.
type region struct {
	cfg    *Config
	name   string
	api    LookupAPI
	pacer  *pacer
	cancel context.CancelFunc // Tail's lock
	// wake interrupts a wait when a rewind is asked for.
	wake chan struct{}

	// The rest up to mu belongs to the goroutine.

	// seen has the events read, by ID. It is pruned to what a later read can
	// meet again.
	seen map[string]mark
	// gaps has at most two spans. The first is being read. The second collects
	// whatever is added meanwhile, so that adding never sends the reading of
	// the first back to its start. replays is the same, for rewinds.
	gaps, replays []*span
	reread        *span
	// yielded counts the requests of a re-read since a replay last had one.
	yielded int
	// nextPoll and nextReread are when each is due.
	nextPoll, nextReread time.Time
	// polled and rereadAt are when the last poll and the last re-read began
	// whose events are all read or in a gap.
	polled, rereadAt time.Time
	failures         int
	retryAt          time.Time
	clipped          bool

	mu       sync.Mutex
	health   Health
	rewindTo time.Time // zero when none is asked for
	// rewindAt is when the last rewind was asked for, and rewinds counts them.
	rewindAt time.Time
	rewinds  uint64
}

// mark is what is remembered of an event that was read.
type mark struct {
	at time.Time
	// rewind is how many rewinds had been asked for when it was last delivered.
	rewind uint64
	// replayed: a replay was the first to read it, and no poll has come by.
	replayed bool
}

// replayShare is how many requests a re-read and a replay share for one of the
// replay's. With 10 calls a second a re-read has requests to spare, and with
// 11 it still ends within its interval at this share. With 12 it does not end
// in time even alone, and a replay makes it later: the region is then not
// current for some minutes of the hour that the replay takes.
const replayShare = 12

// clockSlack is how far past the time a rewind was asked for its replay reads.
// What was delivered by then was called by then, so the time itself would do
// if this clock and CloudTrail's agreed. A minute allows for one that is
// behind. Events that arrive late need no allowance: they were not delivered
// yet, and the polls and the re-reads find them as they do any other.
const clockSlack = time.Minute

// span is a stretch of history to read in full, newest first.
type span struct {
	// rewind is the last rewind that this span answers, and zero when it answers
	// none. It delivers again what was last delivered before that rewind.
	rewind uint64
	// poll and replay say which kind of work it is, for the two that differ in
	// what they make of an event.
	poll, replay bool
	from         time.Time
	// to is zero for a span that reaches the newest event. A replay ends where
	// its rewind was asked for: what came later was never lost.
	to    time.Time
	token *string
	// oldest is the time of the oldest event read so far.
	oldest time.Time
	// due is when a re-read was, and began when its first page was first asked
	// for. What arrived since then is for the next read to find.
	due, began time.Time
}

func newRegion(cfg *Config, name string, p *pacer) *region {
	return &region{
		cfg:    cfg,
		name:   name,
		api:    cfg.Client(name),
		pacer:  p,
		wake:   make(chan struct{}, 1),
		seen:   map[string]mark{},
		health: Health{Region: name, Added: time.Now(), Behind: true},
	}
}

func (r *region) snapshot() Health {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.health
}

func (r *region) rewind(to time.Time) {
	r.mu.Lock()
	if r.rewindTo.IsZero() || to.Before(r.rewindTo) {
		r.rewindTo = to
	}
	r.rewindAt = time.Now()
	r.rewinds++
	r.health.Behind = true
	r.mu.Unlock()
	select {
	case r.wake <- struct{}{}:
	default:
	}
}

func (r *region) run(ctx context.Context) {
	now := time.Now()
	r.polled, r.rereadAt = now, now
	r.nextPoll, r.nextReread = now.Add(r.cfg.PollInterval), now.Add(r.cfg.RereadInterval)
	r.gaps = add(r.gaps, now.Add(-r.cfg.Lookback), time.Time{}, 0)

	for ctx.Err() == nil {
		r.applyRewind()
		now := time.Now()
		if r.reread == nil && !now.Before(r.nextReread) {
			r.reread = &span{from: r.lateFrom(r.rereadAt), due: now}
			r.nextReread = now.Add(r.cfg.RereadInterval)
		}
		switch {
		case now.Before(r.retryAt):
			_ = sleepUntil(ctx, r.retryAt, r.wake)
		case !now.Before(r.nextPoll):
			r.nextPoll = now.Add(r.cfg.PollInterval)
			r.poll(ctx, now)
		case len(r.gaps) > 0:
			if r.step(ctx, r.gaps[0]) {
				r.gaps = r.gaps[1:]
			}
		case r.reread != nil && (len(r.replays) == 0 || r.yielded < replayShare-1):
			r.yielded++
			if r.step(ctx, r.reread) {
				r.rereadAt, r.reread, r.clipped = r.reread.began, nil, false
			}
		case len(r.replays) > 0:
			r.yielded = 0
			if r.step(ctx, r.replays[0]) {
				r.replays = r.replays[1:]
			}
		default:
			next := r.nextPoll
			if r.nextReread.Before(next) {
				next = r.nextReread
			}
			_ = sleepUntil(ctx, next, r.wake)
		}
		r.updateHealth()
	}
}

// poll reads new events: from the newest back to a page with nothing new. It
// uses at most half of the requests that fit between polls, so that gaps and
// re-reads progress however busy the account is, and leaves the rest as a gap.
func (r *region) poll(ctx context.Context, began time.Time) {
	budget := max(1, int(r.cfg.PollInterval/r.cfg.RequestInterval)/2)
	s := &span{from: r.lateFrom(r.polled), poll: true}
	for page := range budget {
		out, err := r.lookup(ctx, s)
		if err != nil {
			if page > 0 {
				// What it read is read, and the rest is a gap. A request
				// failed, so it is not a poll that succeeded.
				r.gaps = add(r.gaps, s.from, s.oldest, 0)
				r.donePoll(began, false)
			}
			// With nothing read, the next poll starts where this one did.
			return
		}
		fresh := r.take(ctx, s, out.Events)
		s.token = out.NextToken
		// An empty page with a token says nothing about the pages below it.
		if s.token == nil || len(out.Events) > 0 && fresh == 0 {
			r.donePoll(began, true)
			return
		}
	}
	// The requests it had all answered, so it is a poll that succeeded.
	r.gaps = add(r.gaps, s.from, s.oldest, 0)
	r.donePoll(began, true)
}

// donePoll notes a poll whose events are all read or in a gap. It succeeded if
// every request of it was answered.
func (r *region) donePoll(began time.Time, succeeded bool) {
	r.polled = began
	if succeeded {
		r.mu.Lock()
		r.health.LastPoll = began
		r.mu.Unlock()
	}
	r.prune()
}

// step reads one page of a span and reports whether it was the last.
func (r *region) step(ctx context.Context, s *span) bool {
	out, err := r.lookup(ctx, s)
	if err != nil {
		if isExpiredToken(err) {
			// Go on from the oldest event read. Another may share its second.
			s.token = nil
			if !s.oldest.IsZero() {
				s.to = s.oldest
			}
		}
		return false
	}
	r.take(ctx, s, out.Events)
	s.token = out.NextToken
	return s.token == nil
}

// lookup makes one request, within the region's limit.
func (r *region) lookup(ctx context.Context, s *span) (*cloudtrail.LookupEventsOutput, error) {
	if err := r.pacer.wait(ctx); err != nil {
		return nil, err
	}
	if s.token == nil {
		// Not later: the pages of one read have the same range.
		s.from = r.within(s.from)
		// A read that starts over after its token expired goes on below what
		// it has read, so it still began when its first page was asked for.
		if s.began.IsZero() {
			s.began = time.Now()
		}
	}
	in := &cloudtrail.LookupEventsInput{
		LookupAttributes: []types.LookupAttribute{{
			AttributeKey: types.LookupAttributeKeyReadOnly, AttributeValue: aws.String("false"),
		}},
		MaxResults: aws.Int32(50),
		// Whole seconds, as in the events. Both ends are inclusive.
		StartTime: aws.Time(s.from.Truncate(time.Second)),
		NextToken: s.token,
	}
	if !s.to.IsZero() {
		in.EndTime = aws.Time(s.to.Add(time.Second - 1).Truncate(time.Second))
	}
	reqCtx, cancel := context.WithTimeout(ctx, r.cfg.RequestTimeout)
	defer cancel()
	out, err := r.api.LookupEvents(reqCtx, in, func(o *cloudtrail.Options) { o.Retryer = aws.NopRetryer{} })
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	r.recordResult(err)
	return out, err
}

// recordResult keeps the region's error, and sets the wait after a failure.
func (r *region) recordResult(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	was := r.health.Err
	if err == nil {
		r.health.Err = nil
		r.failures = 0
		if was != nil {
			r.cfg.Logger.Info("reading the region's event history again", "region", r.name)
		}
		return
	}
	wait := r.cfg.MaxBackoff
	if r.failures < 16 {
		wait = min(wait, r.cfg.MinBackoff<<r.failures)
	}
	r.failures++
	// Up to a fifth less, so that regions do not retry in step.
	wait -= time.Duration(rand.Int64N(int64(wait)/5 + 1))
	r.retryAt = time.Now().Add(wait)
	r.health.Err = &RegionError{Region: r.name, Kind: classify(err), Err: err}
	if was == nil || was.Kind != r.health.Err.Kind {
		r.cfg.Logger.Warn("cannot read the region's event history",
			"region", r.name, "kind", r.health.Err.Kind, "error", err, "retry_in", wait)
	}
}

// take delivers the events of one page that were not read before, and answers
// how many were new to this kind of work, the dropped ones included.
func (r *region) take(ctx context.Context, s *span, events []types.Event) (fresh int) {
	for _, raw := range events {
		if ctx.Err() != nil {
			return fresh
		}
		id, at := aws.ToString(raw.EventId), aws.ToTime(raw.EventTime)
		if at.IsZero() {
			at = time.Now()
		}
		if s.oldest.IsZero() || at.Before(s.oldest) {
			s.oldest = at
		}
		m, ok := r.seen[id]
		if ok && m.replayed && s.poll {
			// Delivered, and new here: a replay read it out of turn, and what
			// lies below it may not have been read at all.
			m.replayed = false
			r.seen[id] = m
			fresh++
			continue
		}
		if ok && m.rewind >= s.rewind {
			continue
		}
		if id != "" {
			// Delivered after every rewind asked for so far, so none of them
			// repeats it.
			r.seen[id] = mark{at: at, rewind: r.asked(), replayed: s.replay && (!ok || m.replayed)}
		}
		fresh++

		rec, err := decodeRecord(aws.ToString(raw.CloudTrailEvent))
		if err == nil {
			if why := rec.drop(); why != "" {
				r.dropped(&r.health.Dropped, why)
				continue
			}
		}
		var ev Event
		if err == nil {
			ev, err = rec.event()
		}
		if err != nil {
			r.dropped(&r.health.Unreadable, Unreadable)
			r.cfg.Logger.Warn("skipped an event that cannot be read", "region", r.name, "event_id", id, "error", err)
			continue
		}
		r.cfg.Deliver(ev)
		r.count(&r.health.Delivered)
	}
	return fresh
}

func (r *region) dropped(n *uint64, why Drop) {
	r.count(n)
	if r.cfg.Dropped != nil {
		r.cfg.Dropped(r.name, why)
	}
}

func (r *region) asked() uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.rewinds
}

func (r *region) count(n *uint64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	*n++
}

// lateFrom is how far back a read must go to find the events that arrived
// since a read that began at t, the late ones included.
func (r *region) lateFrom(t time.Time) time.Time {
	return t.Add(r.cfg.RereadInterval - r.cfg.RereadWindow)
}

// within bounds how far back a read goes, and says so when it leaves something
// out, once until a re-read is done.
func (r *region) within(from time.Time) time.Time {
	oldest := time.Now().Add(-r.cfg.MaxReplay)
	// A first read asks for exactly the limit, a moment ago. That loses nothing
	// worth a warning.
	if !from.Before(oldest.Add(-time.Minute)) {
		return from
	}
	if !r.clipped {
		r.clipped = true
		r.cfg.Logger.Warn("not reading the region's event history as far back as it is unread",
			"region", r.name, "unread_since", from, "reading_from", oldest)
	}
	return oldest
}

// add puts a stretch of history into gaps. A gap that no request was made
// for yet is widened. So there are at most two: the one being read, and one
// for all that is added meanwhile. Replays are not widened: each keeps the
// count of the rewind that asked for it (applyRewind).
func add(spans []*span, from, to time.Time, rewind uint64) []*span {
	n := len(spans)
	if n == 0 || !spans[n-1].began.IsZero() {
		return append(spans, &span{from: from, to: to, rewind: rewind})
	}
	last := spans[n-1]
	if from.Before(last.from) {
		last.from = from
	}
	if to.IsZero() || !last.to.IsZero() && to.After(last.to) {
		last.to = to
	}
	last.rewind = max(last.rewind, rewind)
	return spans
}

// rest is the newest time that a span is still to read: where it has got to,
// or its end. A span with no end that has begun, though no page has named an
// event yet, has its newest at when it began: its requests' range was fixed
// then. Zero is no end.
func (s *span) rest() time.Time {
	if !s.oldest.IsZero() {
		return s.oldest
	}
	if s.to.IsZero() && !s.began.IsZero() {
		return s.began
	}
	return s.to
}

func (r *region) applyRewind() {
	r.mu.Lock()
	from, at, asked := r.rewindTo, r.rewindAt, r.rewinds
	r.rewindTo = time.Time{}
	r.mu.Unlock()
	if from.IsZero() {
		return
	}
	if from.After(at) {
		from = at
	}
	// What was read stays in seen, so that a poll still stops where it would
	// have. A span tells by the count which events to deliver again.
	from, to := from.Truncate(time.Second), at.Add(clockSlack)
	// What a gap or a replay is still to read of this, it reads after the
	// rewind was asked for. It answers the rewind for that part, and only the
	// rest is a replay of its own.
	//
	// A gap reads history no poll has delivered, so raising its count repeats
	// nothing. A replay's range was delivered by the polls since its own
	// rewind, so it takes a newer count only when this rewind asks for all
	// that it is still to read; otherwise this rewind is a replay of its own.
	for _, s := range slices.Concat(r.gaps, r.replays) {
		rest := s.rest()
		if rest.IsZero() || rest.After(to) {
			rest = to
		}
		start := s.from.Truncate(time.Second)
		if s.replay && from.After(start) {
			continue
		}
		if !from.Before(start) && from.Before(rest) {
			s.rewind = max(s.rewind, asked)
			from = rest
		}
	}
	if from.Before(to) {
		r.replays = append(r.replays, &span{from: from, to: to, rewind: asked, replay: true})
	}
}

// prune forgets the events that no later read can meet.
//
// A replay keeps less than a gap does. A gap must not deliver what was read
// before it, anywhere in its range. A replay delivers its range whatever is
// remembered, and must only not repeat itself: when its token expires it goes
// on from where it has got to, and meets the events of that second again. So
// a day of a busy region, read again, is not a day of events remembered.
func (r *region) prune() {
	keep := r.lateFrom(r.polled)
	if t := r.lateFrom(r.rereadAt); t.Before(keep) {
		// The re-read in progress, if any, starts here too.
		keep = t
	}
	for _, s := range r.gaps {
		if s.from.Before(keep) {
			keep = s.from
		}
	}
	keep = keep.Truncate(time.Second)
	for id, m := range r.seen {
		if m.at.Before(keep) && !r.replaying(m) {
			delete(r.seen, id)
		}
	}
}

// replaying reports whether a replay, under way or queued, is still to read
// an event that was delivered since its rewind. Only such a mark stops the
// replay from delivering it twice: one older than the rewind is delivered
// again anyway, so it need not be kept.
func (r *region) replaying(m mark) bool {
	for _, s := range r.replays {
		rest := s.rest().Add(time.Second - 1).Truncate(time.Second)
		if m.rewind >= s.rewind && !m.at.After(rest) && !m.at.Before(s.from.Truncate(time.Second)) {
			return true
		}
	}
	return false
}

func (r *region) updateHealth() {
	r.mu.Lock()
	defer r.mu.Unlock()
	// A re-read that outlasts its interval means that late events are not
	// being found in time.
	late := r.reread != nil && time.Since(r.reread.due) > r.cfg.RereadInterval
	r.health.Behind = len(r.gaps) > 0 || len(r.replays) > 0 || late || !r.rewindTo.IsZero()
	// A replay does not make the region less current: the polls stop where they
	// would without it, and it gives way to the re-reads.
	if len(r.gaps) == 0 && !late {
		r.health.CurrentAt = r.polled
	}
}
