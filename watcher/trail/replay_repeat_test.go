package trail

import (
	"testing"
	"testing/synctest"
	"time"
)

// A second rewind, asked for while a long replay is under way, is queued. What
// the polls deliver after it is asked for must not be delivered again by it.
func TestQueuedReplayDoesNotRepeatWhatPollsDelivered(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, at := busyTrail(t, 7, 100)
		tail, got := startTail(t, Config{}, []string{west}, f)
		time.Sleep(50*time.Minute + 500*time.Millisecond)
		before1 := got.all()
		since1 := time.Now().Add(-45 * time.Minute).Truncate(time.Second)
		tail.Rewind(west, since1)
		time.Sleep(3 * time.Minute)
		before2 := got.all()
		since2 := time.Now().Add(-30 * time.Second).Truncate(time.Second)
		tail.Rewind(west, since2)
		time.Sleep(40 * time.Minute)
		if h := health(t, tail, west); h.Behind {
			t.Fatalf("health %+v, still behind", h)
		}
		wrong := 0
		for id, n := range got.all() {
			want := 1
			if before1[id] > 0 && !at[id].Before(since1) {
				want++
			}
			if before2[id] > 0 && !at[id].Before(since2) {
				want++
			}
			if n == want {
				continue
			}
			if wrong++; wrong <= 3 {
				t.Errorf("%s (at %v after rewind 2) delivered %d times, want %d", id, at[id].Sub(since2.Add(30*time.Second)), n, want)
			}
		}
		if wrong > 3 {
			t.Errorf("and %d more", wrong-3)
		}
	})
}

// Two rewinds queued behind a long replay used to be merged into one span with the
// later count, so the first one's range was delivered again for the second.
func TestQueuedReplaysKeepTheirOwnCount(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, at := busyTrail(t, 7, 100)
		tail, got := startTail(t, Config{}, []string{west}, f)
		time.Sleep(50*time.Minute + 500*time.Millisecond)
		before1 := got.all()
		since1 := time.Now().Add(-45 * time.Minute).Truncate(time.Second)
		tail.Rewind(west, since1)
		time.Sleep(3 * time.Minute)
		before2 := got.all()
		since2 := time.Now().Add(-30 * time.Second).Truncate(time.Second)
		tail.Rewind(west, since2)
		time.Sleep(3 * time.Minute)
		before3 := got.all()
		since3 := time.Now().Add(-30 * time.Second).Truncate(time.Second)
		tail.Rewind(west, since3)
		time.Sleep(40 * time.Minute)
		wrong := 0
		for id, n := range got.all() {
			want := 1
			for _, b := range []struct {
				m map[string]int
				s time.Time
			}{{before1, since1}, {before2, since2}, {before3, since3}} {
				if b.m[id] > 0 && !at[id].Before(b.s) {
					want++
				}
			}
			if n == want {
				continue
			}
			if wrong++; wrong <= 3 {
				t.Errorf("%s delivered %d times, want %d", id, n, want)
			}
		}
		if wrong > 3 {
			t.Errorf("and %d more", wrong-3)
		}
	})
}
