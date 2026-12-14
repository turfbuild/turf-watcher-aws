package input

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/turfbuild/turf-watcher-go/feed"
	"github.com/turfbuild/turf-watcher-go/watcher"

	"github.com/turfbuild/turf-watcher-aws/watcher/match"
	"github.com/turfbuild/turf-watcher-aws/watcher/service"
	"github.com/turfbuild/turf-watcher-aws/watcher/trail"
)

// Input is one drift source's feed.Input. Account makes it.
//
// Its state is under the Account's lock.
type Input struct {
	a    *Account
	sink feed.Sink
	log  *slog.Logger

	// set is the watch set last applied, from Apply until Stop.
	set *watcher.WatchSet
	// why is what the feed said of it, until the input can report on it.
	why *feed.Reason
	// index is nil until the account is known, and after Stop.
	index   *match.Index
	regions []string
	// order are the items by position in the set.
	order []*item
	// items are the same by identity. They stay over a Stop, so that what is
	// then read again is not signalled again.
	items map[string]*item

	// floors are the times, by region, before which events are not this source's
	// concern: they are from before it started, or too old to be remembered in
	// items.
	floors map[string]time.Time
	// resume is how far back the next followed set starts, when a Stop or a
	// loss says further than the lookback.
	resume time.Time
	// blind are the needed regions that could not be read when last looked at.
	blind []string
}

var _ feed.Input = (*Input)(nil)

// errTooOld is for an engine that does not say what an identity is.
var errTooOld = errors.New("the watch set names no resource types: this watcher needs Turf 1.7.1 or later")

type item struct {
	identity string
	// engine is the last version that the engine answered for the object, and
	// version the last one known, with what was signalled since.
	engine, version string
	// signalled are the events already handed to the feed, with their times.
	signalled map[string]time.Time
	// told: some resync said that the object is uncovered.
	told bool
}

// Apply implements feed.Input.
func (in *Input) Apply(_ context.Context, set watcher.WatchSet, why feed.Reason) {
	in.a.mu.Lock()
	defer in.a.mu.Unlock()
	in.set, in.why = &set, &why
	in.followLocked()
}

// followLocked starts on the set last applied, once the account is known.
func (in *Input) followLocked() {
	a := in.a
	if in.set == nil || a.who == nil {
		return
	}
	now := time.Now()
	lookback := now.Add(-a.cfg.Tail.Lookback)

	// How far back: for a first set, to the lookback or the last Stop. For a
	// later one, to what may have come before its new items did.
	first := in.index == nil
	from := now.Add(-a.cfg.NewItemWindow)
	if first {
		from = lookback
		if !in.resume.IsZero() && in.resume.Before(from) {
			from = in.resume
		}
		in.resume = time.Time{}
	}

	in.index = a.newIndex(in.set.Items)
	in.regions = in.index.Regions()

	before := in.items
	in.items, in.order = make(map[string]*item, len(in.set.Items)), make([]*item, len(in.set.Items))
	read := map[string]bool{}
	uncovered := 0
	for i, it := range in.set.Items {
		x := before[it.IdentityJSON]
		if region := in.index.Region(i); (x == nil || first) && slices.Contains(in.regions, region) {
			read[region] = true
		}
		if x == nil {
			x = &item{identity: it.IdentityJSON, signalled: map[string]time.Time{}}
		}
		x.engine, x.version = it.ResourceVersion, it.ResourceVersion
		in.items[x.identity], in.order[i] = x, x
		if in.index.Uncovered(i) != "" {
			uncovered++
		}
	}

	added := a.setRegionsLocked()
	for region := range read {
		start := from
		if added[region] && lookback.Before(start) {
			start = lookback // the tail starts there
		}
		if floor, ok := in.floors[region]; !ok || start.Before(floor) {
			in.floors[region] = start
		}
		if !added[region] || start.Before(lookback) {
			a.rewindLocked(region, start, now)
		}
	}
	in.log.Info("following the watch set", "items", len(in.order), "regions", in.regions, "without_coverage", uncovered)
	if in.tooOld() {
		in.log.Error("cannot watch", "error", errTooOld)
	}
	in.reportLocked(a.sightLocked(now))
}

func (in *Input) tooOld() bool { return len(in.order) > 0 && !in.index.Typed() }

// reportLocked asks for the resync that the last Apply is owed, once every
// region was read or is known not to be.
func (in *Input) reportLocked(seen map[string]sight) {
	if in.why == nil || in.index == nil {
		return
	}
	for _, region := range in.regions {
		if s, ok := seen[region]; !ok || s.pending {
			return
		}
	}
	in.sink.RequestResync(*in.why)
	in.why = nil
	in.blind = in.blindLocked(seen)
}

// eventLocked signals the items among the objects that an event wrote, and
// reports whether there were any and whether a signal was new.
func (in *Input) eventLocked(e trail.Event, objects []service.Object) (matched, signalled bool) {
	if in.index == nil || len(objects) == 0 {
		return false, false
	}
	for _, i := range in.index.Match(e.Account, e.Region, objects) {
		matched = true
		x := in.order[i]
		if _, done := x.signalled[e.ID]; done || e.Time.Before(in.floors[e.Region]) {
			continue
		}
		// The engine was told of an event at or after this one, so it read, or
		// will read, the object after both calls were made.
		if !e.Time.After(versionTime(x.engine)) {
			continue
		}
		x.signalled[e.ID] = e.Time
		signalled = true
		s := in.signal(x, e)
		if versionTime(s.ResourceVersion).After(versionTime(x.version)) {
			x.version = s.ResourceVersion
		}
		in.sink.Signal(s)
	}
	return matched, signalled
}

func (in *Input) signal(x *item, e trail.Event) watcher.Signal {
	s := watcher.Signal{
		IdentityJSON:    x.identity,
		ResourceVersion: e.Time.UTC().Format(time.RFC3339) + "/" + e.ID,
		ObservedAt:      e.Time,
		Echo:            e.Caller.Matches(in.a.cfg.OwnPrincipals),
	}
	if who := e.Caller.Principal; who != "" {
		s.Managers = []string{who}
	} else if who := e.Caller.InvokedBy; who != "" {
		s.Managers = []string{who}
	}
	if s.Echo {
		// The engine reads nothing for an echo. With a version, it would look
		// as if it had, and a change by someone else from just before, which
		// arrives later or is replayed, would be skipped as older.
		s.ResourceVersion = ""
	}
	return s
}

// versionTime is the event time in a version that signal made, or zero.
func versionTime(version string) time.Time {
	at, _, _ := strings.Cut(version, "/")
	t, err := time.Parse(time.RFC3339, at)
	if err != nil {
		return time.Time{}
	}
	return t
}

// Stop implements feed.Input.
func (in *Input) Stop() {
	a := in.a
	a.mu.Lock()
	defer a.mu.Unlock()
	in.set, in.why = nil, nil
	if in.index == nil {
		return
	}
	// The next set starts where reading got to, less the time that events may
	// take to arrive. A region that was never up to date got nowhere.
	late := a.cfg.Tail.RereadWindow - a.cfg.Tail.RereadInterval
	reached := time.Now()
	for _, h := range a.tail.Health() {
		if !slices.Contains(in.regions, h.Region) {
			continue
		}
		at := h.CurrentAt
		if at.IsZero() {
			at = in.floors[h.Region].Add(late)
		}
		if at.Before(reached) {
			reached = at
		}
	}
	in.lostSinceLocked(reached.Add(-late))
	in.index, in.regions, in.order = nil, nil, nil
	a.setRegionsLocked()
}

// lostSinceLocked makes the next followed set start no later than this.
func (in *Input) lostSinceLocked(since time.Time) {
	if in.resume.IsZero() || since.Before(in.resume) {
		in.resume = since
	}
}

// Resync implements feed.Input. What was dropped is read again: the tail goes
// back to the earliest of it and signals from there. Nothing else is lost while
// the tail runs, since it keeps track of what it has not read.
func (in *Input) Resync(_ context.Context, req feed.ResyncRequest) ([]watcher.ResyncItem, bool) {
	a := in.a
	a.mu.Lock()
	defer a.mu.Unlock()
	if req.Dropped > 0 {
		for _, x := range in.items {
			for id, at := range x.signalled {
				if !at.Before(req.Since) {
					delete(x.signalled, id)
				}
			}
			// The engine may not have heard of what was signalled since.
			x.version = x.engine
		}
		if in.index == nil {
			in.lostSinceLocked(req.Since)
		}
		for _, region := range in.regions {
			if req.Since.Before(in.floors[region]) {
				in.floors[region] = req.Since
			}
			a.tail.Rewind(region, req.Since)
		}
		in.log.Info("reading again what could not be delivered", "since", req.Since, "dropped_signals", req.Dropped)
	}
	if in.index == nil || in.tooOld() {
		return nil, false
	}
	return in.uncoveredLocked(a.sightLocked(time.Now()))
}

// uncoveredLocked answers the items that no signal would come for, with the
// reason, and those that once were among them and are in sight again, at the
// last version known. The engine keeps what it was told of an item until it is
// told otherwise. It is told so every time, since the input does not hear
// whether a report got through.
func (in *Input) uncoveredLocked(seen map[string]sight) (items []watcher.ResyncItem, post bool) {
	for i, x := range in.order {
		why := in.index.Uncovered(i)
		if why == "" {
			why = seen[in.index.Region(i)].blind
		}
		switch {
		case why != "":
			x.told = true
			items = append(items, watcher.ResyncItem{IdentityJSON: x.identity, Uncovered: true, Reason: why})
		case x.told:
			items = append(items, watcher.ResyncItem{IdentityJSON: x.identity, ResourceVersion: x.version})
		}
	}
	return items, len(items) > 0
}

func (in *Input) blindLocked(seen map[string]sight) []string {
	var out []string
	for _, region := range in.regions {
		if seen[region].blind != "" {
			out = append(out, region)
		}
	}
	return out
}

// noteSightLocked asks for a resync when a needed region can no longer be read,
// or can again.
func (in *Input) noteSightLocked(seen map[string]sight) {
	if in.index == nil {
		return
	}
	if in.why != nil {
		in.reportLocked(seen)
		return
	}
	now := in.blindLocked(seen)
	if slices.Equal(now, in.blind) {
		return
	}
	lost := slices.ContainsFunc(now, func(r string) bool { return !slices.Contains(in.blind, r) })
	in.blind = now
	if lost {
		in.sink.RequestResync(feed.Reason{Cause: feed.ListFailed, Detail: "cannot read " + strings.Join(now, ", ")})
	} else {
		in.sink.RequestResync(feed.Reason{Cause: feed.Relist, Detail: "a region can be read again"})
	}
}

// pruneLocked forgets a region's events that will not be read again, once all
// that was asked for has been read. An event older than the floor is then
// ignored, so another source's rewind repeats nothing here.
func (in *Input) pruneLocked(seen map[string]sight, now time.Time) {
	if in.index == nil {
		return
	}
	floor := now.Add(-in.a.cfg.Tail.Lookback - in.a.cfg.Tail.RereadWindow)
	for _, h := range in.a.tail.Health() {
		if slices.Contains(in.regions, h.Region) && !h.Behind && seen[h.Region] == (sight{}) && floor.After(in.floors[h.Region]) {
			in.floors[h.Region] = floor
		}
	}
	for i, x := range in.order {
		floor := in.floors[in.index.Region(i)]
		for id, at := range x.signalled {
			if at.Before(floor) {
				delete(x.signalled, id)
			}
		}
	}
}

// Watching implements feed.Input. A region that cannot be read makes its items
// uncovered, and the rest is still watched: only with no region in sight does
// the input watch nothing.
func (in *Input) Watching() error {
	seen, err := in.sights()
	if err != nil || len(seen) == 0 || slices.Contains(seen, sight{}) {
		return err
	}
	return seen[0].err()
}

// Ready implements feed.Input: every region that the set needs is read, and was
// read once in full.
func (in *Input) Ready() error {
	seen, err := in.sights()
	if err != nil {
		return err
	}
	for _, s := range seen {
		if err := s.err(); err != nil {
			return err
		}
	}
	return nil
}

// sights are the sights of the regions that the set needs.
func (in *Input) sights() ([]sight, error) {
	a := in.a
	a.mu.Lock()
	defer a.mu.Unlock()
	switch {
	case a.who == nil:
		return nil, a.unidentified()
	case in.index == nil:
		return nil, errors.New("no watch set yet")
	case in.tooOld():
		return nil, errTooOld
	}
	seen := a.sightLocked(time.Now())
	out := make([]sight, len(in.regions))
	for i, region := range in.regions {
		out[i] = seen[region]
	}
	return out, nil
}
