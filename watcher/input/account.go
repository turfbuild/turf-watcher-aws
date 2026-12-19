// Package input is the AWS half of a Turf watcher: feed.Input over CloudTrail's
// Event history.
//
// An Account reads one AWS account's history once, for any number of drift
// sources, since the quota is the account's. Each source has an Input, which
// keeps its own watch set and reports to its own feed.
//
// CloudTrail is a log, so a loss is made good by reading again, and an Input
// remembers which events it has signalled so that reading again repeats none.
package input

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/turfbuild/turf-watcher-go/feed"
	"github.com/turfbuild/turf-watcher-go/watcher"

	"github.com/turfbuild/turf-watcher-aws/watcher/match"
	"github.com/turfbuild/turf-watcher-aws/watcher/service"
	"github.com/turfbuild/turf-watcher-aws/watcher/trail"
)

// Config is an Account's. Zero durations take the defaults given.
type Config struct {
	// Tail is how Event history is read. The account sets Deliver and Dropped.
	// Its Lookback is how far back a source's first watch set is told of.
	Tail trail.Config
	// Identify names the account. Required. It is tried again until it
	// answers, and nothing is watched before that.
	Identify func(context.Context) (Identity, error)
	// Rules say what a call wrote. service.Default when nil.
	Rules *service.Registry
	// Ignore are calls to leave out, as "lambda.amazonaws.com:PublishVersion",
	// with the event's own name.
	Ignore []string
	// OwnPrincipals are the callers whose changes are the provider's own, as
	// trail.Caller.Matches takes them. Their signals are echoes.
	OwnPrincipals []string

	// NewItemWindow is how far back to read when an object joins a watch set:
	// its first events may have arrived before it did. 10 min.
	NewItemWindow time.Duration
	// RewindInterval spaces those reads, for one region. 1 min.
	RewindInterval time.Duration

	// Logger is slog's default when nil.
	Logger *slog.Logger
	// Metrics may be nil.
	Metrics *Metrics
}

// Account reads one AWS account's Event history for its Inputs.
type Account struct {
	cfg  Config
	log  *slog.Logger
	tail *trail.Tail

	// mu guards what follows and every Input's state. Nothing that takes long
	// runs under it but the building of an index.
	mu     sync.Mutex
	who    *Identity
	whoErr error // why who is still nil
	inputs []*Input
	// tailed are the regions the tail has.
	tailed map[string]bool
	// rewinds are the coalesced reads for new items, by region.
	rewinds map[string]*rewind
	// noted are the calls already logged as missing from the rules, by call
	// and the form that the rules know it in, if any.
	noted map[string]bool
}

type rewind struct {
	// to is the pending one, zero when there is none.
	to   time.Time
	last time.Time
}

// NewAccount makes an Account. It reads nothing until Run.
func NewAccount(cfg Config) (*Account, error) {
	if cfg.Identify == nil {
		return nil, errors.New("input: Identify is required")
	}
	def := func(d *time.Duration, v time.Duration) {
		if *d <= 0 {
			*d = v
		}
	}
	def(&cfg.Tail.Lookback, time.Hour)
	def(&cfg.Tail.RereadInterval, 5*time.Minute)
	def(&cfg.Tail.RereadWindow, 15*time.Minute)
	def(&cfg.NewItemWindow, 10*time.Minute)
	def(&cfg.RewindInterval, time.Minute)
	def(&cfg.Tail.StaleAfter, time.Minute)
	if cfg.Rules == nil {
		cfg.Rules = service.Default
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	if cfg.Metrics == nil {
		cfg.Metrics = NewMetrics(nil)
	}
	a := &Account{cfg: cfg, log: cfg.Logger, tailed: map[string]bool{}, rewinds: map[string]*rewind{}, noted: map[string]bool{}}
	cfg.Tail.Logger = cfg.Logger
	cfg.Tail.Deliver = a.deliver
	cfg.Tail.Dropped = func(region string, why trail.Drop) { cfg.Metrics.event(region, string(why)) }
	tail, err := trail.New(cfg.Tail)
	if err != nil {
		return nil, err
	}
	a.tail = tail
	cfg.Metrics.follow(tail.Health)
	return a, nil
}

// Input adds a drift source. sink is its feed, and name is for the log.
func (a *Account) Input(name string, sink feed.Sink) *Input {
	in := &Input{a: a, sink: sink, log: a.log.With("source", name), items: map[watcher.Object]*item{}, floors: map[string]time.Time{}, owed: map[string]time.Time{}}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.inputs = append(a.inputs, in)
	return in
}

// Run reads until ctx ends.
func (a *Account) Run(ctx context.Context) error {
	var wg sync.WaitGroup
	wg.Go(func() { a.tail.Run(ctx) })
	wg.Go(func() { a.identify(ctx) })
	wg.Go(func() { a.tend(ctx) })
	wg.Wait()
	return nil
}

// identify learns the account, and then follows the watch sets that came
// before it was known.
func (a *Account) identify(ctx context.Context) {
	for wait := time.Second; ; wait = min(2*wait, time.Minute) {
		who, err := a.cfg.Identify(ctx)
		if ctx.Err() != nil {
			return
		}
		a.mu.Lock()
		a.whoErr = err
		if err == nil {
			a.log.Info("watching the AWS account", "account", who.Account)
			a.who = &who
			for _, in := range a.inputs {
				in.followLocked()
			}
		}
		a.mu.Unlock()
		if err == nil {
			return
		}
		a.log.Warn("cannot tell which AWS account this is; retrying", "error", err, "in", wait)
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

// tend does what is due: coalesced rewinds, a word to the feeds when a region
// can no longer be read or can again, and forgetting old events.
func (a *Account) tend(ctx context.Context) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	lastPrune := time.Now()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		now := time.Now()
		a.mu.Lock()
		for region := range a.rewinds {
			a.flushLocked(region, now)
		}
		sight := a.sightLocked(now)
		for _, in := range a.inputs {
			in.noteSightLocked(sight)
		}
		if now.Sub(lastPrune) >= time.Minute {
			lastPrune = now
			for _, in := range a.inputs {
				in.pruneLocked(sight, now)
			}
		}
		a.mu.Unlock()
	}
}

// deliver hands one event to every source.
func (a *Account) deliver(e trail.Event) {
	a.mu.Lock()
	defer a.mu.Unlock()
	var objects []service.Object
	outcome := string(service.Ignored)
	if call := e.Source + ":" + e.Name; !slices.Contains(a.cfg.Ignore, call) {
		var of service.Outcome
		objects, of = a.cfg.Rules.Resolve(e)
		outcome = string(of)
		if of == service.Mapped {
			outcome = outcomeUnmatched
		}
		if of == service.NoRule || of == service.Unnamed || of == service.NotMapped {
			// Once for each form of a call that the rules know, and once for
			// the rest of it, with no more of it than its name.
			why, form := a.cfg.Rules.Known(e)
			if key := call + " " + form; !a.noted[key] {
				a.noted[key] = true
				switch {
				case of == service.NotMapped:
					a.log.Debug("a call writes something that no rule covers", "call", call, "why", why, "event_id", e.ID)
				case of == service.Unnamed && why != "":
					a.log.Info("a call does not name the object that it may have written; the engine's sweep finds the change", "call", call, "form", form, "why", why, "event_id", e.ID)
				default:
					a.log.Warn("the rules miss a call that may write a watched object; please report it", "call", call, "why", of, "event_id", e.ID)
				}
			}
		}
	}
	for _, in := range a.inputs {
		switch matched, signalled := in.eventLocked(e, objects); {
		case signalled:
			outcome = outcomeDelivered
		case matched && outcome != outcomeDelivered:
			outcome = outcomeKnown
		}
	}
	a.cfg.Metrics.event(e.Region, outcome)
}

// setRegionsLocked tails what the inputs need together, and answers the regions
// that were not tailed before. The tail reads those back by its lookback.
func (a *Account) setRegionsLocked() (added map[string]bool) {
	want := map[string]bool{}
	for _, in := range a.inputs {
		for _, region := range in.regions {
			want[region] = true
		}
	}
	added = map[string]bool{}
	for region := range want {
		if !a.tailed[region] {
			added[region] = true
		}
	}
	for region := range a.rewinds {
		if !want[region] {
			delete(a.rewinds, region)
		}
	}
	a.tailed = want
	a.tail.SetRegions(slices.Sorted(maps.Keys(want)))
	return added
}

// rewindLocked reads a region again from a time, at once or, if that was done
// less than RewindInterval ago, together with whatever else is asked by then.
func (a *Account) rewindLocked(region string, to, now time.Time) {
	r := a.rewinds[region]
	if r == nil {
		r = &rewind{}
		a.rewinds[region] = r
	}
	if r.to.IsZero() || to.Before(r.to) {
		r.to = to
	}
	a.flushLocked(region, now)
}

func (a *Account) flushLocked(region string, now time.Time) {
	r := a.rewinds[region]
	if r.to.IsZero() || !r.last.IsZero() && now.Sub(r.last) < a.cfg.RewindInterval {
		return
	}
	a.tail.Rewind(region, r.to)
	r.to, r.last = time.Time{}, now
}

// sight is what the watcher sees of a region.
type sight struct {
	// pending: it was not read yet, and nothing says that it cannot be.
	pending bool
	// blind is why it cannot be read, or not up to date. It names no more than
	// the region and the kind of failure.
	blind string
}

func (s sight) err() error {
	switch {
	case s.blind != "":
		return errors.New(s.blind)
	case s.pending:
		return errors.New("still reading CloudTrail's event history for the first time")
	}
	return nil
}

// sightLocked is the sight of each region that is tailed.
func (a *Account) sightLocked(now time.Time) map[string]sight {
	out := map[string]sight{}
	for _, h := range a.tail.Health() {
		var s sight
		switch {
		case h.Err != nil && h.Err.Kind == trail.Denied:
			s.blind = "AWS denies the watcher the CloudTrail event history of " + h.Region
		case now.Sub(h.CurrentAt) <= a.cfg.Tail.StaleAfter:
		case h.CurrentAt.IsZero() && h.Err == nil && now.Sub(h.Added) <= a.cfg.Tail.StaleAfter:
			s.pending = true
		case h.Err != nil:
			s.blind = "the CloudTrail event history of " + h.Region + " cannot be read"
		default:
			s.blind = "the CloudTrail event history of " + h.Region + " is not read up to date"
		}
		out[h.Region] = s
	}
	return out
}

// newIndex indexes a watch set for this account.
func (a *Account) newIndex(items []watcher.WatchItem) *match.Index {
	in := make([]match.Item, len(items))
	for i, it := range items {
		in[i] = match.Item{Type: it.ResourceType, Identity: it.IdentityJSON}
	}
	return match.NewIndex(a.cfg.Rules, in, match.Scope{Account: a.who.Account, Partition: a.who.Partition})
}

// unidentified is why nothing is watched yet. It goes to whoever asks a probe,
// so it does not quote AWS: a refusal there can name the role and the account.
// The log has it.
func (a *Account) unidentified() error {
	if a.whoErr != nil {
		return errors.New("AWS does not say which account this is; the log has the reason")
	}
	return errors.New("asking AWS which account this is")
}
