package trail

import (
	"context"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudtrail"
	"github.com/aws/aws-sdk-go-v2/service/cloudtrail/types"
)

// region tails one region. Its goroutine makes every request, one at a time,
// and shares them between three kinds of work:
//
//   - polls, when one is due, for new events
//   - gaps, the stretches of history not yet read: the lookback at the start,
//     a rewind, and what a poll had to leave
//   - the re-read for late events
//
// The rule that makes it safe for a poll to stop at the first page with
// nothing new: whatever lies below that page has been read, is in a gap, or
// arrived late and will be found by a re-read.
type region struct {
	cfg    *Config
	name   string
	api    LookupAPI
	pacer  *pacer
	cancel context.CancelFunc // Tail's lock
	// wake interrupts a wait when a rewind is asked for.
	wake chan struct{}

	// The rest up to mu belongs to the goroutine.

	// seen has the events read, by ID, with their times. It is pruned to what
	// a later read can meet again.
	seen map[string]time.Time
	// gaps has at most two spans. The first is being read. The second collects
	// whatever is added meanwhile, so that adding never sends the reading of
	// the first back to its start.
	gaps   []*span
	reread *span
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
}

// span is a stretch of history to read in full, newest first.
type span struct {
	from time.Time
	// to is zero for a span that reaches the newest event.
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
		seen:   map[string]time.Time{},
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
	r.addGap(now.Add(-r.cfg.Lookback), time.Time{})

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
		case r.reread != nil:
			if r.step(ctx, r.reread) {
				r.rereadAt, r.reread, r.clipped = r.reread.began, nil, false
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
	s := &span{from: r.lateFrom(r.polled)}
	for page := range budget {
		out, err := r.lookup(ctx, s)
		if err != nil {
			if page == 0 {
				// Nothing was read, so the next poll starts where this one did.
				return
			}
			break
		}
		fresh := r.take(ctx, s, out.Events)
		s.token = out.NextToken
		// An empty page with a token says nothing about the pages below it.
		if s.token == nil || len(out.Events) > 0 && fresh == 0 {
			r.polled = began
			r.mu.Lock()
			r.health.LastPoll = began
			r.mu.Unlock()
			r.prune()
			return
		}
	}
	r.addGap(s.from, s.oldest)
	r.polled = began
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
// how many those were, the dropped ones included.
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
		if _, ok := r.seen[id]; ok {
			continue
		}
		if id != "" {
			r.seen[id] = at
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

func (r *region) addGap(from, to time.Time) {
	if len(r.gaps) < 2 {
		r.gaps = append(r.gaps, &span{from: from, to: to})
		return
	}
	// The last one has not been started: widen it.
	last := r.gaps[len(r.gaps)-1]
	if from.Before(last.from) {
		last.from = from
	}
	if to.IsZero() || !last.to.IsZero() && to.After(last.to) {
		last.to = to
	}
}

func (r *region) applyRewind() {
	r.mu.Lock()
	to := r.rewindTo
	r.rewindTo = time.Time{}
	r.mu.Unlock()
	if to.IsZero() {
		return
	}
	if now := time.Now(); to.After(now) {
		to = now
	}
	to = to.Truncate(time.Second)
	for id, at := range r.seen {
		if !at.Before(to) {
			delete(r.seen, id)
		}
	}
	r.addGap(to, time.Time{})
}

// prune forgets the events that no later read can meet.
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
	for id, at := range r.seen {
		if at.Before(keep) {
			delete(r.seen, id)
		}
	}
}

func (r *region) updateHealth() {
	r.mu.Lock()
	defer r.mu.Unlock()
	// A re-read that outlasts its interval means that late events are not
	// being found in time.
	late := r.reread != nil && time.Since(r.reread.due) > r.cfg.RereadInterval
	r.health.Behind = len(r.gaps) > 0 || late || !r.rewindTo.IsZero()
	if !r.health.Behind {
		r.health.CurrentAt = r.polled
	}
}
