package trail

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func health(t *testing.T, tail *Tail, region string) Health {
	t.Helper()
	for _, h := range tail.Health() {
		if h.Region == region {
			return h
		}
	}
	t.Fatalf("no health for %s", region)
	return Health{}
}

// kindOf is the kind of a Current error for one region, or "".
func kindOf(err error) ErrorKind {
	var re *RegionError
	if errors.As(err, &re) {
		return re.Kind
	}
	return ""
}

func TestStartsWithTheLookbackAndFollows(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fakeTrail{tb: t, region: west}
		now := time.Now()
		f.add("too-old", now.Add(-61*time.Minute), 0)
		f.add("old", now.Add(-59*time.Minute), 0)
		tail, got := startTail(t, Config{}, []string{west}, f)
		if kind := kindOf(tail.Current([]string{west})); kind != Behind {
			t.Errorf("before the first read: %q, want behind", kind)
		}
		synctest.Wait()
		got.onlyOnce(t, []string{"old"})
		if err := tail.Current([]string{west}); err != nil {
			t.Errorf("after the first read: %v", err)
		}

		// A call shows two minutes after it was made, and the next poll has it.
		made := time.Now()
		f.add("new", made, 2*time.Minute)
		time.Sleep(2*time.Minute - time.Second)
		if got.count("new") != 0 {
			t.Error("delivered before it was visible")
		}
		time.Sleep(17 * time.Second)
		got.onlyOnce(t, []string{"old", "new"})
		if h := health(t, tail, west); h.Delivered != 2 || h.Err != nil || h.Behind || time.Since(h.LastPoll) > 15*time.Second {
			t.Errorf("health %+v", h)
		}
	})
}

// An event that arrives late lies below newer ones that were read already. A
// poll stops above it, and the re-read finds it.
func TestLateArrival(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fakeTrail{tb: t, region: west}
		var ids []string
		for i := range 120 {
			id := fmt.Sprintf("busy-%03d", i)
			ids = append(ids, id)
			f.add(id, time.Now().Add(time.Duration(i)*time.Second), time.Second)
		}
		f.add("late", time.Now(), 4*time.Minute)
		_, got := startTail(t, Config{}, []string{west}, f)
		time.Sleep(4*time.Minute + 50*time.Second)
		if got.count("late") != 0 {
			t.Fatal("a poll found it: the test does not test the re-read")
		}
		time.Sleep(20 * time.Second)
		got.onlyOnce(t, append(ids, "late"))
	})
}

func TestDuplicatesAndMemory(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fakeTrail{tb: t, region: west}
		var ids []string
		for i := range 6 * 60 * 2 { // one every ten seconds for two hours
			id := fmt.Sprintf("e-%04d", i)
			ids = append(ids, id)
			f.add(id, time.Now().Add(time.Duration(i)*10*time.Second), 90*time.Second)
		}
		tail, got := startTail(t, Config{}, []string{west}, f)
		time.Sleep(2*time.Hour + 5*time.Minute)
		got.onlyOnce(t, ids)
		// Let the worker stop before looking inside it.
		r := tail.regions[west]
		tail.SetRegions(nil)
		synctest.Wait()
		// 15 minutes of events, and what came since the last prune.
		if n := len(r.seen); n > 6*21 {
			t.Errorf("%d events remembered", n)
		}
	})
}

func TestEmptyPageWithAToken(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fakeTrail{tb: t, region: west}
		// Every other answer is empty and says there is more.
		f.empty = func(n int) bool { return n%2 == 0 }
		f.add("old", time.Now().Add(-time.Minute), 0)
		_, got := startTail(t, Config{}, []string{west}, f)
		time.Sleep(5 * time.Second)
		f.add("new", time.Now(), 0)
		time.Sleep(20 * time.Second)
		got.onlyOnce(t, []string{"old", "new"})
	})
}

func TestThrottledPartWay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fakeTrail{tb: t, region: west}
		tail, got := startTail(t, Config{}, []string{west}, f)
		time.Sleep(10 * time.Second)

		// Four pages come at once. The poll reads the first and then fails
		// three times. The next poll finds its first page read already, and
		// must not take that for the end.
		var ids []string
		for i := range 180 {
			id := fmt.Sprintf("e-%03d", i)
			ids = append(ids, id)
			f.add(id, time.Now().Add(-time.Duration(i)*time.Second/2), 0)
		}
		n := len(f.requestTimes())
		f.setFail(func(i int) error {
			if i > n && i <= n+3 {
				return apiError("ThrottlingException")
			}
			return nil
		})
		time.Sleep(8 * time.Second)
		if h := health(t, tail, west); h.Err == nil || h.Err.Kind != Throttled || !h.Behind {
			t.Errorf("health %+v, want throttled and behind", h)
		}
		// The first poll there was, and it did not succeed.
		if h := health(t, tail, west); !h.LastPoll.IsZero() {
			t.Errorf("the last poll that succeeded began at %v, and none did", h.LastPoll)
		}
		// Still within StaleAfter.
		if err := tail.Current([]string{west}); err != nil {
			t.Errorf("one failure made the region stale: %v", err)
		}
		time.Sleep(time.Minute)
		got.onlyOnce(t, ids)
		if h := health(t, tail, west); h.Err != nil || h.Behind || time.Since(h.LastPoll) > 15*time.Second {
			t.Errorf("health %+v, want recovered", h)
		}
		// 5, 10 and 20 seconds, less up to a fifth.
		at := f.requestTimes()[n+1:]
		for i, want := range []time.Duration{5 * time.Second, 10 * time.Second, 20 * time.Second} {
			if d := at[i+1].Sub(at[i]); d < want*4/5 || d > want {
				t.Errorf("wait %d was %v, want up to %v", i, d, want)
			}
		}
	})
}

func TestDeniedRegion(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, e := &fakeTrail{tb: t, region: west}, &fakeTrail{tb: t, region: east}
		denied := apiError("AccessDeniedException")
		e.fail = func(int) error { return denied }
		tail, got := startTail(t, Config{}, []string{west, east}, w, e)
		start := time.Now()
		time.Sleep(2 * time.Hour)

		err := tail.Current([]string{west, east})
		if kindOf(err) != Denied || !errors.Is(err, denied) {
			t.Errorf("Current = %v, want denied", err)
		}
		if err := tail.Current([]string{west}); err != nil {
			t.Errorf("the other region: %v", err)
		}
		if n := len(e.requestTimes()); n < 100 || n > 160 {
			t.Errorf("%d requests in two hours of denials, want about one a minute", n)
		}

		// Once allowed, it reads the whole time it missed.
		e.add("during", start.Add(5*time.Minute), time.Minute)
		e.setFail(nil)
		time.Sleep(70 * time.Second)
		got.onlyOnce(t, []string{"during"})
		if err := tail.Current([]string{west, east}); err != nil {
			t.Errorf("after the grant: %v", err)
		}

		// A region that was read and is then denied goes stale.
		e.setFail(func(int) error { return denied })
		time.Sleep(80 * time.Second)
		if kind := kindOf(tail.Current([]string{east})); kind != Denied {
			t.Errorf("denied later: %q", kind)
		}
	})
}

// What is unread for longer than MaxReplay is left out, with one warning.
func TestMaxReplay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fakeTrail{tb: t, region: west}
		var log bytes.Buffer
		_, got := startTail(t, Config{MaxReplay: 6 * time.Hour, Logger: slog.New(slog.NewTextHandler(&log, nil))}, []string{west}, f)
		time.Sleep(time.Minute)
		f.setFail(func(int) error { return apiError("AccessDeniedException") })
		f.add("lost", time.Now().Add(time.Hour), 0)
		f.add("kept", time.Now().Add(6*time.Hour), 0)
		time.Sleep(10 * time.Hour)
		f.setFail(nil)
		time.Sleep(5 * time.Minute)
		got.onlyOnce(t, []string{"kept"})
		synctest.Wait()
		if n := strings.Count(log.String(), "as far back as it is unread"); n != 1 {
			t.Errorf("%d warnings", n)
		}
	})
}

func TestRegionSetChanges(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, e := &fakeTrail{tb: t, region: west}, &fakeTrail{tb: t, region: east}
		w.add("west", time.Now(), 0)
		e.add("east", time.Now(), 0)
		tail, got := startTail(t, Config{}, []string{west}, w, e)
		time.Sleep(time.Minute)
		got.onlyOnce(t, []string{"west"})
		if kind := kindOf(tail.Current([]string{east})); kind != NotTailed {
			t.Errorf("a region outside the set: %q", kind)
		}

		tail.SetRegions([]string{west, east})
		time.Sleep(time.Second)
		got.onlyOnce(t, []string{"west", "east"})

		tail.SetRegions([]string{east})
		time.Sleep(time.Second)
		n := len(w.requestTimes())
		time.Sleep(10 * time.Minute)
		if len(w.requestTimes()) != n {
			t.Error("a removed region is still read")
		}
		if h := tail.Health(); len(h) != 1 || h[0].Region != east {
			t.Errorf("health %+v", h)
		}

		// Leaving and coming back at once does not double the rate: the fake
		// checks every gap between requests.
		for range 5 {
			tail.SetRegions([]string{west, east})
			time.Sleep(100 * time.Millisecond)
			tail.SetRegions([]string{east})
		}
		tail.SetRegions([]string{west, east})
		time.Sleep(time.Minute)
		if err := tail.Current([]string{west, east}); err != nil {
			t.Error(err)
		}
	})
}

func TestSetRegionsFromDeliver(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, e := &fakeTrail{tb: t, region: west}, &fakeTrail{tb: t, region: east}
		w.add("west", time.Now(), 0)
		e.add("east", time.Now(), 0)
		got := newSink()
		var tail atomic.Pointer[Tail]
		started := make(chan struct{})
		tl, _ := startTail(t, Config{Deliver: func(ev Event) {
			<-started
			got.deliver(ev)
			tail.Load().SetRegions([]string{west, east})
			tail.Load().Health()
		}}, []string{west}, w, e)
		tail.Store(tl)
		close(started)
		time.Sleep(time.Minute)
		got.onlyOnce(t, []string{"west", "east"})
	})
}

func TestRewind(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fakeTrail{tb: t, region: west}
		now := time.Now()
		for _, m := range []int{70, 50, 20, 5} {
			f.add(fmt.Sprintf("m%d", m), now.Add(-time.Duration(m)*time.Minute), 0)
		}
		tail, got := startTail(t, Config{}, []string{west}, f)
		time.Sleep(time.Minute)
		got.onlyOnce(t, []string{"m50", "m20", "m5"})

		if !tail.Rewind(west, now.Add(-20*time.Minute)) {
			t.Error("the region is tailed")
		}
		if h := health(t, tail, west); !h.Behind {
			t.Error("not behind although a rewind is to be read")
		}
		time.Sleep(5 * time.Second)
		for id, want := range map[string]int{"m70": 0, "m50": 1, "m20": 2, "m5": 2} {
			if n := got.count(id); n != want {
				t.Errorf("%s was delivered %d times, want %d", id, n, want)
			}
		}
		if h := health(t, tail, west); h.Behind {
			t.Error("still behind after the rewind was read")
		}

		// Further back than the start, and than it may go.
		tail.Rewind(west, now.Add(-365*24*time.Hour))
		time.Sleep(5 * time.Second)
		for id, want := range map[string]int{"m70": 1, "m50": 2, "m20": 3, "m5": 3} {
			if n := got.count(id); n != want {
				t.Errorf("%s was delivered %d times, want %d", id, n, want)
			}
		}
		if tail.Rewind(east, now) {
			t.Error("rewound a region that is not tailed")
		}
		time.Sleep(time.Hour)
		if n := got.count("m5"); n != 3 {
			t.Errorf("m5 came again: %d times", n)
		}
	})
}

// busyTrail has a number of calls a second from now on, for some minutes. It
// answers when each was made.
func busyTrail(t *testing.T, perSecond, minutes int) (*fakeTrail, map[string]time.Time) {
	f, at := &fakeTrail{tb: t, region: west}, map[string]time.Time{}
	start := time.Now()
	for i := range perSecond * 60 * minutes {
		id := fmt.Sprintf("e-%05d", i)
		at[id] = start.Add(time.Duration(i) * time.Second / time.Duration(perSecond))
		f.add(id, at[id], time.Second)
	}
	return f, at
}

// wantReplayed checks that the events read before a rewind, and made since the
// time that it went back to, were delivered twice, and all others once.
func wantReplayed(t *testing.T, got *sink, before map[string]int, at map[string]time.Time, since time.Time) {
	t.Helper()
	wrong := 0
	for id, n := range got.all() {
		want := 1
		if before[id] == 1 && !at[id].Before(since) {
			want = 2
		}
		if n == want {
			continue
		}
		if wrong++; wrong <= 3 {
			t.Errorf("%s was delivered %d times, want %d", id, n, want)
		}
	}
	if wrong > 3 {
		t.Errorf("and so were %d more", wrong-3)
	}
}

// Ten calls a second are what a region can read, with a little to spare. A
// rewind there takes a quarter of an hour, on what the polls and the re-reads
// leave. The region says that it is behind and stays current meanwhile: its
// polls stop where they would without the rewind, and find what is new.
func TestCurrentWhileReplaying(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, at := busyTrail(t, 10, 50)
		tail, got := startTail(t, Config{}, []string{west}, f)
		// Not in the instant of a request.
		time.Sleep(20*time.Minute + 500*time.Millisecond)
		if err := tail.Current([]string{west}); err != nil {
			t.Fatalf("before the rewind: %v", err)
		}
		asked, before := time.Now(), got.all()
		// The tail reads whole seconds.
		since := asked.Add(-10 * time.Minute).Truncate(time.Second)
		tail.Rewind(west, since)

		replaying := 0
		for range 20 * 60 {
			time.Sleep(time.Second)
			if err := tail.Current([]string{west}); err != nil {
				t.Fatalf("%v after the rewind: %v", time.Since(asked), err)
			}
			if health(t, tail, west).Behind {
				replaying++
			}
		}
		if replaying < 60 || replaying > 18*60 {
			t.Errorf("behind for %d s after the rewind, want some minutes", replaying)
		}
		wantReplayed(t, got, before, at, since)
		if n := len(got.all()); n < 10*60*40-200 {
			t.Errorf("%d events read in 40 minutes", n)
		}
	})
}

// A replay ends where its rewind was asked for, however long it takes: what
// came later was never lost. A second rewind asks again only for what was
// delivered before it.
func TestReplayEndsWhereItWasAsked(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, at := busyTrail(t, 5, 50)
		tail, got := startTail(t, Config{}, []string{west}, f)
		// A re-read has begun, and the replays share its requests.
		time.Sleep(20*time.Minute + 2500*time.Millisecond)
		since := time.Now().Add(-10 * time.Minute).Truncate(time.Second)
		tail.Rewind(west, since)
		time.Sleep(20 * time.Second)
		again := since.Add(time.Minute)
		before, asked := got.all(), time.Now()
		tail.Rewind(west, again)
		time.Sleep(10 * time.Minute)
		if h := health(t, tail, west); h.Behind {
			t.Errorf("health %+v, want not behind", h)
		}

		replays := 0
		for _, r := range f.asked() {
			if r.to.IsZero() {
				continue // a poll or a re-read
			}
			replays++
			if r.to.After(asked.Add(clockSlack + time.Second)) {
				t.Errorf("a replay read from %v to %v; the last rewind was asked for at %v", r.from, r.to, asked)
			}
		}
		if replays == 0 {
			t.Error("no request had an end: the test does not test a replay")
		}
		wrong := 0
		for id, n := range got.all() {
			want := 1
			switch was := before[id]; {
			case was > 0 && !at[id].Before(again):
				want = was + 1
			case was > 0 && !at[id].Before(since):
				want = 2
			}
			if n == want {
				continue
			}
			if wrong++; wrong <= 3 {
				t.Errorf("%s was delivered %d times, want %d", id, n, want)
			}
		}
		if wrong > 3 {
			t.Errorf("and so were %d more", wrong-3)
		}
	})
}

// Many calls show at once, just before a rewind. The replay reads the newest of
// them first, out of turn. The next poll does not take that for the place
// where it had stopped: it reads all of them, and the region is not called
// current with some unread.
func TestPollReadsOnPastWhatAReplayRead(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, _ := busyTrail(t, 10, 20)
		tail, got := startTail(t, Config{}, []string{west}, f)
		// A re-read is under way, so the replay has few requests.
		time.Sleep(21*time.Minute + 10*time.Second)
		shown := time.Now()
		var burst []string
		for i := range 300 {
			burst = append(burst, fmt.Sprintf("burst-%03d", i))
			late := time.Minute + time.Duration(i)*100*time.Millisecond
			f.add(burst[i], shown.Add(-late), late)
		}
		time.Sleep(600 * time.Millisecond)
		tail.Rewind(west, time.Now().Add(-10*time.Minute))

		unread := func() (n int) {
			for _, id := range burst {
				if got.count(id) == 0 {
					n++
				}
			}
			return n
		}
		// Before the next poll.
		time.Sleep(4 * time.Second)
		if n := unread(); n == 0 || n == len(burst) {
			t.Fatalf("%d of the burst unread before the next poll: the test does not test a replay that reads a part of it", n)
		}
		for unread() > 0 {
			if h := health(t, tail, west); h.CurrentAt.After(shown) {
				t.Fatalf("current as of %v after the burst showed, with %d of it unread", h.CurrentAt.Sub(shown), unread())
			}
			if time.Since(shown) > 30*time.Second {
				t.Fatalf("%d of the burst unread after %v: the polls left it to the replay", unread(), time.Since(shown))
			}
			time.Sleep(time.Second)
		}
		for _, id := range burst {
			if n := got.count(id); n != 1 {
				t.Errorf("%s was delivered %d times", id, n)
			}
		}
	})
}

// Several sources start in one region: the first has the last hour read, and
// each of the others rewinds to it. The read that is under way answers them for
// what it has not got to, and each replays only what it had.
func TestRewindsIntoTheFirstRead(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, start := &fakeTrail{tb: t, region: west}, time.Now()
		var ids []string
		for i := range 6 * 60 * 80 { // six a second, from an hour ago
			ids = append(ids, fmt.Sprintf("e-%05d", i))
			f.add(ids[i], start.Add(-time.Hour+time.Duration(i)*time.Second/6), time.Second)
		}
		tail, got := startTail(t, Config{}, []string{west}, f)
		time.Sleep(50 * time.Millisecond)
		tail.Rewind(west, start.Add(-time.Hour))
		time.Sleep(time.Minute)
		tail.Rewind(west, start.Add(-time.Hour))
		asked := time.Now()

		// The hour is 432 pages, and the two replays are a few more.
		time.Sleep(17 * time.Minute)
		if h := health(t, tail, west); h.Behind || tail.Current([]string{west}) != nil {
			t.Errorf("health %+v, want current and not behind", h)
		}
		got.mu.Lock()
		defer got.mu.Unlock()
		for _, id := range ids[:6*60*60] {
			if n := got.got[id]; n < 1 || n > 3 || got.last[id].Before(asked) {
				t.Fatalf("%s was delivered %d times, last at %v; the last rewind was asked for at %v", id, n, got.last[id], asked)
			}
		}
	})
}

// A long replay remembers no more than a region does without one: of what it
// has read, only where it has got to.
func TestReplayForgetsWhatItRead(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, _ := busyTrail(t, 7, 60)
		tail, _ := startTail(t, Config{}, []string{west}, f)
		time.Sleep(50*time.Minute + 500*time.Millisecond)
		tail.Rewind(west, time.Now().Add(-45*time.Minute))
		time.Sleep(9 * time.Minute)
		// Let the worker stop before looking inside it.
		r := tail.regions[west]
		tail.SetRegions(nil)
		synctest.Wait()
		if len(r.replays) == 0 || time.Since(r.replays[0].oldest) < 25*time.Minute {
			t.Fatal("the replay has ended, or has not got far: the test does not test a long one")
		}
		// 15 minutes of events, and what came since the last prune.
		if n := len(r.seen); n > 7*60*21 {
			t.Errorf("%d events remembered, %d minutes' worth", n, n/7/60)
		}
	})
}

// A replay whose token expires goes on from where it had got to, long after
// the re-reads have left that behind. It repeats nothing of that second.
func TestExpiredTokenInAReplay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, at := busyTrail(t, 7, 70) // several in each second, across the page ends
		tail, got := startTail(t, Config{}, []string{west}, f)
		time.Sleep(45*time.Minute + 500*time.Millisecond)
		before, asked := got.all(), time.Now()
		since := asked.Add(-40 * time.Minute).Truncate(time.Second)
		// Once, some minutes into the replay, in a request of it that is the
		// first after a poll: the poll has pruned what is remembered.
		var expired atomic.Bool
		var last time.Time
		f.setExpire(func(int) bool {
			if !f.ended {
				return false
			}
			now, before := time.Now(), last
			last = now
			polled := !before.IsZero() && before.Truncate(15*time.Second) != now.Truncate(15*time.Second) && now.Second()%15 >= 7
			return polled && now.Sub(asked) > 8*time.Minute && expired.CompareAndSwap(false, true)
		})
		tail.Rewind(west, since)
		time.Sleep(22 * time.Minute)
		if h := health(t, tail, west); h.Behind || !expired.Load() {
			t.Fatalf("health %+v, expired %v: the test does not test a replay that starts over and ends", h, expired.Load())
		}
		wantReplayed(t, got, before, at, since)
	})
}

// A region with more than ten calls a second has no request to spare. A rewind
// there has a share of the requests of the re-reads, so that it ends. With 11 a
// second the re-reads still end in time, and the region stays current. With 12
// they are late even without a rewind, and later with one: the region says for
// some minutes that it is not current.
func TestReplayInARegionWithNothingToSpare(t *testing.T) {
	for _, tt := range []struct {
		perSecond, minutes, watched int
		// least and most are the seconds for which the region is not current.
		least, most int
	}{
		{perSecond: 11, minutes: 10, watched: 50},
		{perSecond: 12, minutes: 5, watched: 40, least: 1, most: 5 * 60},
	} {
		t.Run(fmt.Sprint(tt.perSecond, " a second"), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				f, at := busyTrail(t, tt.perSecond, 25+tt.watched)
				tail, got := startTail(t, Config{}, []string{west}, f)
				time.Sleep(20*time.Minute + 500*time.Millisecond)
				before := got.all()
				since := time.Now().Add(-time.Duration(tt.minutes) * time.Minute).Truncate(time.Second)
				tail.Rewind(west, since)
				stale := 0
				for range tt.watched * 60 {
					time.Sleep(time.Second)
					if kindOf(tail.Current([]string{west})) == Behind {
						stale++
					}
				}
				if stale < tt.least || stale > tt.most {
					t.Errorf("not current for %d s of %d minutes, want %d to %d", stale, tt.watched, tt.least, tt.most)
				}
				wantReplayed(t, got, before, at, since)
			})
		})
	}
}

// A burst is more than one poll may read. The region says so, reads on, and
// loses nothing.
func TestFallingBehindAndCatchingUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fakeTrail{tb: t, region: west}
		tail, got := startTail(t, Config{}, []string{west}, f)
		time.Sleep(10 * time.Second)
		var ids []string
		for i := range 5000 { // 100 pages
			id := fmt.Sprintf("burst-%04d", i)
			ids = append(ids, id)
			f.add(id, time.Now().Add(-time.Duration(i)*10*time.Millisecond), 0)
		}
		time.Sleep(30 * time.Second)
		if h := health(t, tail, west); !h.Behind {
			t.Errorf("health %+v, want behind", h)
		}
		time.Sleep(50 * time.Second)
		if kind := kindOf(tail.Current([]string{west})); kind != Behind {
			t.Errorf("Current kind %q, want behind", kind)
		}
		// New calls are still found while it catches up.
		f.add("new", time.Now(), 0)
		ids = append(ids, "new")
		time.Sleep(16 * time.Second)
		if got.count("new") != 1 {
			t.Error("a new event waits for the backlog")
		}
		time.Sleep(3 * time.Minute)
		got.onlyOnce(t, ids)
		if err := tail.Current([]string{west}); err != nil {
			t.Errorf("after catching up: %v", err)
		}
	})
}

// While a poll can read all that is new, the region is never behind, not for a
// moment.
func TestNotBehindInTheSteadyState(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fakeTrail{tb: t, region: west}
		for i := range 1800 {
			f.add(fmt.Sprint(i), time.Now().Add(time.Duration(i)*2*time.Second), time.Duration(i%240)*time.Second)
		}
		tail, _ := startTail(t, Config{}, []string{west}, f)
		time.Sleep(5 * time.Second)
		for range 20 * 60 * 10 {
			if h := health(t, tail, west); h.Behind {
				t.Fatalf("behind at %v", time.Now())
			}
			time.Sleep(100 * time.Millisecond)
		}
	})
}

// More calls than the quota can read: it never claims to be current, and once
// the rate drops it finds everything.
func TestOverCapacity(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fakeTrail{tb: t, region: west}
		var ids []string
		for i := range 80 * 120 { // 80 a second for two minutes
			id := fmt.Sprintf("e-%05d", i)
			ids = append(ids, id)
			f.add(id, time.Now().Add(time.Duration(i)*time.Second/80), time.Second)
		}
		tail, got := startTail(t, Config{}, []string{west}, f)
		time.Sleep(90 * time.Second)
		// No poll reads all that is new, and each one succeeds.
		if h := health(t, tail, west); time.Since(h.LastPoll) > 30*time.Second {
			t.Errorf("the last poll was %v ago", time.Since(h.LastPoll))
		}
		time.Sleep(time.Minute)
		if kind := kindOf(tail.Current([]string{west})); kind != Behind {
			t.Errorf("Current kind %q, want behind", kind)
		}
		time.Sleep(20 * time.Minute)
		got.onlyOnce(t, ids)
		if err := tail.Current([]string{west}); err != nil {
			t.Error(err)
		}
	})
}

func TestExpiredToken(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fakeTrail{tb: t, region: west}
		var ids []string
		for i := range 400 { // several in each second, across the page ends
			id := fmt.Sprintf("e-%03d", i)
			ids = append(ids, id)
			f.add(id, time.Now().Add(-time.Duration(i)*time.Second/7), 0)
		}
		f.expire = func(n int) bool { return n == 3 }
		_, got := startTail(t, Config{}, []string{west}, f)
		time.Sleep(time.Minute)
		got.onlyOnce(t, ids)
	})
}

// A re-read whose token expires goes on below what it has read. Its newest
// pages are then as old as its first request, and an event that arrived among
// them since is for the next re-read, which must go back from there.
func TestExpiredTokenInAReread(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fakeTrail{tb: t, region: west}
		start := time.Now()
		var ids []string
		add := func(id string, at time.Time, delay time.Duration) {
			ids = append(ids, id)
			f.add(id, at, delay)
		}
		for i := range 60 {
			add(fmt.Sprintf("old-%02d", i), start.Add(-9*time.Minute+time.Duration(i)*8*time.Second), 0)
		}
		for i := range 120 { // more than two pages, so that polls stop above the late one
			add(fmt.Sprintf("busy-%03d", i), start.Add(time.Duration(i)*2333*time.Millisecond), time.Second)
		}
		// Called at two minutes and shown at six: after the first re-read, at
		// five, has read past it.
		add("late", start.Add(2*time.Minute), 4*time.Minute)

		// The re-read gets two pages. Then nothing answers for nine minutes, and
		// the token of the third is no longer valid.
		from, until := start.Add(5*time.Minute+2500*time.Millisecond), start.Add(14*time.Minute)
		f.fail = func(int) error {
			if now := time.Now(); now.After(from) && now.Before(until) {
				return apiError("ThrottlingException")
			}
			return nil
		}
		var expired atomic.Bool
		f.expire = func(int) bool {
			return !time.Now().Before(until) && expired.CompareAndSwap(false, true)
		}

		tail, got := startTail(t, Config{}, []string{west}, f)
		time.Sleep(until.Sub(start) - time.Second)
		if got.count("late") != 0 || kindOf(tail.Current([]string{west})) != Throttled {
			t.Fatal("the late event was read before the outage, or there was none: the test does not test the re-read")
		}
		time.Sleep(6 * time.Minute)
		if !expired.Load() {
			t.Fatal("no token expired: the test does not test the re-read")
		}
		got.onlyOnce(t, ids)
	})
}

func TestRequestTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fakeTrail{tb: t, region: west, hang: true}
		tail, _ := startTail(t, Config{}, []string{west}, f)
		time.Sleep(31 * time.Second)
		if h := health(t, tail, west); h.Err == nil || h.Err.Kind != Other || !errors.Is(h.Err, context.DeadlineExceeded) {
			t.Errorf("health %+v", h)
		}
	})
}

// Random delays within the promise, random failures and empty pages: every
// event comes exactly once.
func TestNothingLost(t *testing.T) {
	for seed := range uint64(8) {
		t.Run(fmt.Sprint("seed ", seed), func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				rnd := rand.New(rand.NewPCG(seed, 0))
				f := &fakeTrail{tb: t, region: west}
				f.fail = func(int) error {
					switch rnd.IntN(12) {
					case 0:
						return apiError("ThrottlingException")
					case 1:
						return errors.New("connection reset")
					}
					return nil
				}
				f.expire = func(int) bool { return rnd.IntN(12) == 0 }
				f.empty = func(int) bool { return rnd.IntN(8) == 0 }
				var ids []string
				at := time.Now()
				for i := range 2000 {
					id := fmt.Sprintf("e-%04d", i)
					ids = append(ids, id)
					f.add(id, at, time.Duration(rnd.Int64N(int64(5*time.Minute))))
					if rnd.IntN(60) == 0 {
						at = at.Add(time.Duration(rnd.Int64N(int64(4 * time.Minute)))) // a quiet spell
					} else {
						at = at.Add(time.Duration(rnd.Int64N(int64(500 * time.Millisecond))))
					}
				}
				tail, got := startTail(t, Config{}, []string{west}, f)
				time.Sleep(time.Until(at) + 40*time.Minute)
				got.onlyOnce(t, ids)
				if t.Failed() {
					t.Logf("health %+v", tail.Health())
				}
			})
		})
	}
}

func TestUnreadableEventIsCountedAndNotPrinted(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fakeTrail{tb: t, region: west}
		f.addBody("bad", time.Now(), 0, `{"requestParameters":{"password":"hunter2"`)
		f.addBody("worse", time.Now(), 0, `{"eventName":{"password":"hunter2"}}`)
		f.add("good", time.Now(), 0)
		var log bytes.Buffer
		tail, got := startTail(t, Config{Logger: slog.New(slog.NewTextHandler(&log, nil))}, []string{west}, f)
		time.Sleep(time.Minute)
		got.onlyOnce(t, []string{"good"})
		if h := health(t, tail, west); h.Unreadable != 2 {
			t.Errorf("health %+v", h)
		}
		synctest.Wait()
		if s := log.String(); !strings.Contains(s, "event_id=bad") || strings.Contains(s, "hunter2") {
			t.Errorf("log %s", s)
		}
	})
}

func TestNewChecksItsConfig(t *testing.T) {
	ok := Config{Client: func(string) LookupAPI { return nil }, Deliver: func(Event) {}}
	if _, err := New(ok); err != nil {
		t.Error(err)
	}
	for name, change := range map[string]func(*Config){
		"no client":                   func(c *Config) { c.Client = nil },
		"no deliver":                  func(c *Config) { c.Deliver = nil },
		"negative":                    func(c *Config) { c.PollInterval = -1 },
		"replay past the history":     func(c *Config) { c.MaxReplay = 91 * 24 * time.Hour },
		"replay less than lookback":   func(c *Config) { c.MaxReplay = time.Minute },
		"window within its interval":  func(c *Config) { c.RereadWindow = c.RereadInterval + 5*time.Minute },
		"polls with every request":    func(c *Config) { c.PollInterval = time.Second },
		"stale before the next poll":  func(c *Config) { c.StaleAfter = 20 * time.Second },
		"backoff bounds out of order": func(c *Config) { c.MaxBackoff = time.Second },
	} {
		c := ok
		change(&c)
		if _, err := New(c); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestClassify(t *testing.T) {
	for code, want := range map[string]ErrorKind{
		"AccessDeniedException": Denied, "UnrecognizedClientException": Denied,
		"ThrottlingException": Throttled, "InternalFailure": Other, "ExpiredTokenException": Other,
	} {
		if got := classify(fmt.Errorf("operation error: %w", apiError(code))); got != want {
			t.Errorf("%s is %s, want %s", code, got, want)
		}
	}
	if got := classify(errors.New("no route")); got != Other {
		t.Errorf("a network error is %s", got)
	}
}

func TestRunStops(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fakeTrail{tb: t, region: west}
		tail, err := New(Config{Client: func(string) LookupAPI { return f }, Deliver: func(Event) {}})
		if err != nil {
			t.Fatal(err)
		}
		tail.SetRegions([]string{west})
		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()
		tail.Run(ctx)
		n := len(f.requestTimes())
		tail.SetRegions([]string{west, east})
		time.Sleep(time.Hour)
		if len(f.requestTimes()) != n {
			t.Error("requests after Run returned")
		}
		if !slices.IsSortedFunc(f.requestTimes(), time.Time.Compare) {
			t.Error("the fake's clock went back")
		}
	})
}

// What polls leave while a gap is being read collects in one more gap.
func TestGapsMerge(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		now := time.Now()
		ago := func(m int) time.Time { return now.Add(-time.Duration(m) * time.Minute) }
		cfg := Config{Client: func(string) LookupAPI { return nil }, MaxReplay: 24 * time.Hour}
		r := newRegion(&cfg, west, nil)
		r.gaps = add(r.gaps, ago(60), time.Time{}, 0)
		r.gaps[0].began = now
		check := func(from, to time.Time) {
			t.Helper()
			if len(r.gaps) != 2 || !r.gaps[0].from.Equal(ago(60)) || !r.gaps[0].to.IsZero() {
				t.Fatalf("the gap being read was touched: %d gaps", len(r.gaps))
			}
			if g := r.gaps[1]; !g.from.Equal(from) || !g.to.Equal(to) {
				t.Errorf("gap %v to %v, want %v to %v", g.from, g.to, from, to)
			}
		}
		r.gaps = add(r.gaps, ago(20), ago(10), 0)
		check(ago(20), ago(10))
		r.gaps = add(r.gaps, ago(15), ago(5), 0)
		check(ago(20), ago(5))
		r.gaps = add(r.gaps, ago(30), ago(12), 0)
		check(ago(30), ago(5))
		r.gaps = add(r.gaps, ago(8), time.Time{}, 0)
		check(ago(30), time.Time{})
		r.gaps = add(r.gaps, ago(9), ago(1), 0)
		check(ago(30), time.Time{})
	})
}

// A lookback as long as the replay limit is read in full and without a warning.
func TestLookbackAtTheReplayLimitDoesNotWarn(t *testing.T) {
	var log bytes.Buffer
	r := &region{name: "us-west-2", cfg: &Config{MaxReplay: 48 * time.Hour, Logger: slog.New(slog.NewTextHandler(&log, nil))}}
	from := time.Now().Add(-48 * time.Hour)
	time.Sleep(2 * time.Millisecond)
	if got := r.within(from); !got.Equal(from) || log.Len() > 0 {
		t.Fatalf("within(%v) = %v, logged %q", from, got, log.String())
	}
}
