// Package trail tails CloudTrail's Event history: the record of the last 90
// days of management events that every account has, with nothing to set up.
//
// LookupEvents is a search and not a feed. It answers the newest events first,
// one region at a time, and allows two requests a second for each account and
// region. Events arrive in it minutes after the call, in no order. A Tail
// turns it into one stream of successful writes:
//
//   - A poll reads from the newest event back to a page that holds nothing
//     new.
//   - A re-read of the recent past, less often, finds the events that arrived
//     late, below what the polls had already read.
//   - What a poll cannot finish is remembered and read later. Until then the
//     region is reported as behind. Nothing is skipped silently.
//   - What a Rewind asks for again is read on the requests that these leave.
//     The region is no less current for it.
//
// Delivery is at least once, and in no order. An event ID is delivered once
// for as long as the tail remembers it, unless a Rewind asks for it again.
package trail

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudtrail"
)

// LookupAPI is the one AWS call that a Tail makes. *cloudtrail.Client is one.
type LookupAPI interface {
	LookupEvents(context.Context, *cloudtrail.LookupEventsInput, ...func(*cloudtrail.Options)) (*cloudtrail.LookupEventsOutput, error)
}

// Clients answers the client of each region, all with the same configuration.
func Clients(cfg aws.Config) func(region string) LookupAPI {
	return func(region string) LookupAPI {
		return cloudtrail.NewFromConfig(cfg, func(o *cloudtrail.Options) { o.Region = region })
	}
}

// maxHistory is how far back Event history goes.
const maxHistory = 90 * 24 * time.Hour

// Config says what a Tail reads and how often. A zero duration means its
// default.
type Config struct {
	// Client answers the client for a region. Required. The tail turns the
	// client's own retries off, so that every request counts against the
	// limit.
	Client func(region string) LookupAPI
	// Deliver takes one event. Required. Regions deliver at the same time, so
	// it must be safe for that. A region reads no further until it returns.
	Deliver func(Event)
	// Dropped, when not nil, hears of each event that is not delivered. Like
	// Deliver, it must be safe to call from several regions at once.
	Dropped func(region string, why Drop)

	// Lookback is how far back a region is read when it is first tailed.
	// Default 1 h.
	Lookback time.Duration
	// MaxReplay bounds how far back anything is read: after a Rewind, or when a
	// region could not be read for long. What is older is left out, with a
	// warning. Default 24 h, at least Lookback and at most 90 days.
	MaxReplay time.Duration
	// PollInterval is the time between polls for new events. Default 15 s, and
	// at least twice RequestInterval: a poll takes a request, and the rest of
	// the work needs one too.
	PollInterval time.Duration
	// RereadInterval is the time between re-reads for late events. Default
	// 5 min.
	RereadInterval time.Duration
	// RereadWindow is how far back a re-read goes. Default 15 min. An event
	// that arrives up to RereadWindow less RereadInterval after its call is
	// always found.
	RereadWindow time.Duration
	// RequestInterval is the least time between two requests in one region.
	// Default 1 s, which is half the quota. It holds for one Tail, so a
	// process that reads an account has one Tail.
	RequestInterval time.Duration
	// RequestTimeout bounds one request. Default 30 s.
	RequestTimeout time.Duration
	// MinBackoff and MaxBackoff bound the wait after a failed request. It
	// doubles with each failure in a row. Defaults 5 s and 1 min.
	MinBackoff, MaxBackoff time.Duration
	// StaleAfter is how long a region counts as current after it was last read
	// up to date. Default 1 min. It must leave room for two polls.
	StaleAfter time.Duration

	// Logger defaults to slog's. No request or response body is logged.
	Logger *slog.Logger
}

func (c *Config) setDefaults() error {
	if c.Client == nil || c.Deliver == nil {
		return errors.New("trail: Client and Deliver are required")
	}
	for _, d := range []struct {
		name  string
		value *time.Duration
		def   time.Duration
	}{
		{"Lookback", &c.Lookback, time.Hour},
		{"MaxReplay", &c.MaxReplay, max(24*time.Hour, c.Lookback)},
		{"PollInterval", &c.PollInterval, 15 * time.Second},
		{"RereadInterval", &c.RereadInterval, 5 * time.Minute},
		{"RereadWindow", &c.RereadWindow, 15 * time.Minute},
		{"RequestInterval", &c.RequestInterval, time.Second},
		{"RequestTimeout", &c.RequestTimeout, 30 * time.Second},
		{"MinBackoff", &c.MinBackoff, 5 * time.Second},
		{"MaxBackoff", &c.MaxBackoff, time.Minute},
		{"StaleAfter", &c.StaleAfter, time.Minute},
	} {
		if *d.value < 0 {
			return fmt.Errorf("trail: %s is negative", d.name)
		}
		if *d.value == 0 {
			*d.value = d.def
		}
	}
	switch {
	case c.MaxReplay > maxHistory:
		return errors.New("trail: MaxReplay is more than 90 days")
	case c.MaxReplay < c.Lookback:
		return errors.New("trail: MaxReplay is less than Lookback")
	case c.RereadWindow <= c.RereadInterval:
		return errors.New("trail: RereadWindow must be more than RereadInterval, or late events are lost")
	case c.PollInterval < 2*c.RequestInterval:
		return errors.New("trail: PollInterval must be at least twice RequestInterval, or the polls leave no request for the rest")
	case c.StaleAfter < 2*c.PollInterval:
		return errors.New("trail: StaleAfter must be at least twice PollInterval")
	case c.MaxBackoff < c.MinBackoff:
		return errors.New("trail: MaxBackoff is less than MinBackoff")
	}
	if c.Logger == nil {
		c.Logger = slog.Default()
	}
	return nil
}

// Tail reads the Event history of a set of regions. Its methods are safe for
// concurrent use, and Deliver may call them.
type Tail struct {
	cfg Config

	mu      sync.Mutex
	regions map[string]*region
	// pacers outlive their regions, so that a region that leaves and comes back
	// keeps to the limit.
	pacers map[string]*pacer
	// runCtx is set once Run is called.
	runCtx  context.Context
	stopped bool
	wg      sync.WaitGroup
}

// New makes a Tail with no regions.
func New(cfg Config) (*Tail, error) {
	if err := cfg.setDefaults(); err != nil {
		return nil, err
	}
	return &Tail{cfg: cfg, regions: map[string]*region{}, pacers: map[string]*pacer{}}, nil
}

// Run reads until ctx ends, and returns once every region has stopped. It may
// be called once.
func (t *Tail) Run(ctx context.Context) {
	t.mu.Lock()
	t.runCtx = ctx
	for _, r := range t.regions {
		t.start(r)
	}
	t.mu.Unlock()

	<-ctx.Done()
	// No region starts after this, so Wait waits for all of them.
	t.mu.Lock()
	t.stopped = true
	t.mu.Unlock()
	t.wg.Wait()
}

// start needs the lock.
func (t *Tail) start(r *region) {
	if t.runCtx == nil || t.stopped {
		return
	}
	ctx, cancel := context.WithCancel(t.runCtx)
	r.cancel = cancel
	t.wg.Go(func() {
		defer cancel()
		r.run(ctx)
	})
}

// SetRegions changes the set of regions. A new one is read back by the
// lookback. One that leaves is stopped and forgotten, though an event that is
// being delivered still is.
func (t *Tail) SetRegions(names []string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for name, r := range t.regions {
		if !slices.Contains(names, name) {
			if r.cancel != nil {
				r.cancel()
			}
			delete(t.regions, name)
		}
	}
	for _, name := range names {
		if _, ok := t.regions[name]; ok || name == "" {
			continue
		}
		if t.pacers[name] == nil {
			t.pacers[name] = &pacer{interval: t.cfg.RequestInterval}
		}
		r := newRegion(&t.cfg, name, t.pacers[name])
		t.regions[name] = r
		t.start(r)
	}
}

// Rewind reads a region again from a time, and delivers again the events since
// then that were delivered before it was asked for. It is for a caller that
// may have lost what was delivered. It goes no further back than MaxReplay. It
// reports whether the region is tailed.
//
// The region is Behind until that is done, which takes long where there are
// many calls, and it stays current: new events and late ones are read first.
// What a read that is under way has still to deliver is not read twice.
func (t *Tail) Rewind(region string, to time.Time) bool {
	t.mu.Lock()
	r, ok := t.regions[region]
	t.mu.Unlock()
	if ok {
		r.rewind(to)
	}
	return ok
}

// Current answers nil when every one of these regions is being read and is up
// to date. Otherwise it joins one *RegionError for each that is not. A region
// is current while it was read up to date less than StaleAfter ago, so one
// failed request does not count and an outage does.
func (t *Tail) Current(regions []string) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	var errs []error
	for _, name := range regions {
		r, ok := t.regions[name]
		if !ok {
			errs = append(errs, &RegionError{Region: name, Kind: NotTailed})
			continue
		}
		h := r.snapshot()
		if !h.CurrentAt.IsZero() && time.Since(h.CurrentAt) <= t.cfg.StaleAfter {
			continue
		}
		if h.Err != nil {
			errs = append(errs, h.Err)
		} else {
			errs = append(errs, &RegionError{Region: name, Kind: Behind})
		}
	}
	return errors.Join(errs...)
}

// Health is the state of one region.
type Health struct {
	Region string
	// Added is when the region joined the set.
	Added time.Time
	// LastPoll is when the last poll that succeeded began: every request of it
	// was answered. Zero is never. A poll that had to leave some of what is new
	// for later succeeded too.
	LastPoll time.Time
	// CurrentAt is the last time as of which everything that Event history
	// showed had been read. Zero is never. What a Rewind asked for again does
	// not hold it back.
	CurrentAt time.Time
	// Behind: some of the history is still unread, or still to be read again.
	// It is normal after a start, a rewind or a burst of calls.
	Behind bool
	// Err is why the last request failed, or nil when it succeeded.
	Err *RegionError
	// Delivered, Dropped and Unreadable count the events since the region was
	// added. Dropped ones change nothing. Unreadable ones could not be decoded,
	// and are logged by ID.
	Delivered, Dropped, Unreadable uint64
}

// Health answers the state of every region, sorted by name.
func (t *Tail) Health() []Health {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]Health, 0, len(t.regions))
	for _, name := range slices.Sorted(maps.Keys(t.regions)) {
		out = append(out, t.regions[name].snapshot())
	}
	return out
}

// pacer spaces the requests of one region.
type pacer struct {
	interval time.Duration

	mu   sync.Mutex
	next time.Time
}

// wait returns when a request may be made, or ctx's error.
func (p *pacer) wait(ctx context.Context) error {
	p.mu.Lock()
	at := time.Now()
	if p.next.After(at) {
		at = p.next
	}
	p.next = at.Add(p.interval)
	p.mu.Unlock()
	return sleepUntil(ctx, at, nil)
}

// sleepUntil returns at a time, when wake fires, or when ctx ends, with ctx's
// error.
func sleepUntil(ctx context.Context, at time.Time, wake <-chan struct{}) error {
	d := time.Until(at)
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-wake:
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
