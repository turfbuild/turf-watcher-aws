package input

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/cloudtrail"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/turfbuild/turf-watcher-go/feed"
	"github.com/turfbuild/turf-watcher-go/watcher"

	"github.com/turfbuild/turf-watcher-aws/internal/fakeaws"
	"github.com/turfbuild/turf-watcher-aws/watcher/trail"
)

const (
	west = "us-west-2"
	east = "us-east-1"

	// The key order and the spacing are the engine's business.
	hello   = `{"region":"us-west-2", "function_name":"hello","account_id":"111122223333"}`
	other   = `{"region":"us-west-2","function_name":"other","account_id":"111122223333"}`
	param   = `{"account_id":"111122223333","name":"/app/level","region":"us-west-2"}`
	role    = `{"account_id":"111122223333","name":"deployer"}`
	foreign = `{"account_id":"444455556666","region":"eu-west-1","function_name":"hello"}`
	vpc     = `{"account_id":"111122223333","id":"vpc-1","region":"us-west-2"}`

	ada     = "arn:aws:iam::111122223333:user/ada"
	turfRun = "arn:aws:iam::111122223333:role/ci/turf"
)

// sink records what an input reports.
type sink struct {
	mu      sync.Mutex
	signals []watcher.Signal
	resyncs []feed.Reason
}

func (s *sink) Signal(x watcher.Signal) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.signals = append(s.signals, x)
}

func (s *sink) RequestResync(r feed.Reason) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.resyncs = append(s.resyncs, r)
}

// take answers the signals since the last take.
func (s *sink) take() []watcher.Signal {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.signals
	s.signals = nil
	return out
}

func (s *sink) causes() []feed.Cause {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []feed.Cause
	for _, r := range s.resyncs {
		out = append(out, r.Cause)
	}
	s.resyncs = nil
	return out
}

func start(t *testing.T, f *fakeaws.AWS, change func(*Config)) *Account {
	t.Helper()
	cfg := Config{
		Tail:          trail.Config{Client: func(r string) trail.LookupAPI { return f.Trail(r) }},
		Identify:      CallerIdentity(f),
		OwnPrincipals: []string{turfRun},
		Logger:        slog.New(slog.DiscardHandler),
	}
	if change != nil {
		change(&cfg)
	}
	a, err := NewAccount(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { defer close(done); _ = a.Run(ctx) }()
	t.Cleanup(func() { cancel(); <-done })
	return a
}

// typeOf is what the engine would say of the identities above.
func typeOf(identity string) string {
	switch {
	case strings.Contains(identity, "function_name"):
		return "aws_lambda_function"
	case identity == param:
		return "aws_ssm_parameter"
	case identity == role:
		return "aws_iam_role"
	}
	return "aws_example"
}

func object(identity string) watcher.Object {
	return watcher.Object{ResourceType: typeOf(identity), IdentityJSON: identity}
}

func set(identities ...string) watcher.WatchSet {
	var objects []watcher.Object
	for _, id := range identities {
		objects = append(objects, object(id))
	}
	return setOf(objects...)
}

func setOf(objects ...watcher.Object) watcher.WatchSet {
	ws := watcher.WatchSet{Built: true}
	for _, o := range objects {
		ws.Items = append(ws.Items, watcher.WatchItem{Object: o})
	}
	return ws
}

func call(t *testing.T, f *fakeaws.AWS, delay time.Duration, fields ...any) string {
	t.Helper()
	r := fakeaws.Record{"userIdentity": map[string]any{"type": "IAMUser", "arn": ada}}
	for i := 0; i < len(fields); i += 2 {
		r[fields[i].(string)] = fields[i+1]
	}
	id, err := f.Add(r, delay)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func updateFunction(t *testing.T, f *fakeaws.AWS, name string, delay time.Duration, more ...any) string {
	t.Helper()
	return call(t, f, delay, append([]any{"eventSource", "lambda.amazonaws.com", "eventName", "UpdateFunctionConfiguration20150331v2",
		"requestParameters", map[string]any{"functionName": name}}, more...)...)
}

func identities(signals []watcher.Signal) []string {
	var out []string
	for _, s := range signals {
		out = append(out, s.IdentityJSON)
	}
	slices.Sort(out)
	return out
}

func wantSignals(t *testing.T, s *sink, want ...string) {
	t.Helper()
	slices.Sort(want)
	if got := identities(s.take()); !slices.Equal(got, want) {
		t.Errorf("signalled %v, want %v", got, want)
	}
}

var startup = feed.Reason{Cause: feed.Startup}

func TestSignals(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, s := fakeaws.New(), &sink{}
		a := start(t, f, nil)
		in := a.Input("prod", s)
		in.Apply(t.Context(), set(hello, param, role), startup)
		time.Sleep(5 * time.Second)
		if got := s.causes(); !slices.Equal(got, []feed.Cause{feed.Startup}) {
			t.Errorf("resyncs %v", got)
		}
		if err := in.Ready(); err != nil {
			t.Errorf("not ready: %v", err)
		}

		at := time.Now()
		id := updateFunction(t, f, "hello", 0)
		time.Sleep(20 * time.Second)
		want := []watcher.Signal{{
			Object: object(hello), Managers: []string{ada}, ObservedAt: at.UTC(),
			ResourceVersion: at.UTC().Format(time.RFC3339) + "/" + id,
		}}
		if got := s.take(); !reflect.DeepEqual(got, want) {
			t.Errorf("signals %+v\nwant    %+v", got, want)
		}

		call(t, f, 0, "eventSource", "ssm.amazonaws.com", "eventName", "PutParameter", "requestParameters", map[string]any{"name": "/app/level"})
		call(t, f, 0, "eventSource", "iam.amazonaws.com", "eventName", "UpdateAssumeRolePolicy", "awsRegion", east,
			"requestParameters", map[string]any{"roleName": "deployer"})
		// An AWS service, for itself.
		call(t, f, 0, "eventSource", "lambda.amazonaws.com", "eventName", "UpdateFunctionCode", "eventType", "AwsServiceEvent",
			"userIdentity", map[string]any{"invokedBy": "lambda.amazonaws.com"}, "requestParameters", map[string]any{"functionName": "hello"})
		// A failure, and something unrelated.
		updateFunction(t, f, "hello", 0, "errorCode", "AccessDenied")
		updateFunction(t, f, "unmanaged", 0)
		time.Sleep(20 * time.Second)
		got := s.take()
		if ids := identities(got); !slices.Equal(ids, identities([]watcher.Signal{{Object: object(hello)}, {Object: object(param)}, {Object: object(role)}})) {
			t.Errorf("signalled %v", ids)
		}
		for _, x := range got {
			if x.IdentityJSON == hello && !slices.Equal(x.Managers, []string{"lambda.amazonaws.com"}) {
				t.Errorf("managers %v", x.Managers)
			}
		}
		// Hours of re-reading repeat vpc.
		time.Sleep(3 * time.Hour)
		wantSignals(t, s)
	})
}

// A watch set that is replaced before the first one could be reported on still
// owes the report of a start, which lists every item.
func TestAStartIsReportedAfterAnEarlyChange(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, s := fakeaws.New(), &sink{}
		a := start(t, f, nil)
		in := a.Input("prod", s)
		in.Apply(t.Context(), set(hello), startup)
		// The account is not known yet, and no region was read.
		in.Apply(t.Context(), set(hello, other), feed.Reason{Cause: feed.WatchSet, Detail: "version 2"})
		in.Apply(t.Context(), set(hello, other, param), feed.Reason{Cause: feed.WatchSet, Detail: "version 3"})
		time.Sleep(5 * time.Second)
		s.mu.Lock()
		why := slices.Clone(s.resyncs)
		s.mu.Unlock()
		if want := []feed.Reason{startup, {Cause: feed.WatchSet, Detail: "version 3"}}; !slices.Equal(why, want) {
			t.Fatalf("resyncs %v, want %v", why, want)
		}
		if items, post := in.Resync(t.Context(), feed.ResyncRequest{Reasons: why}); !post || len(items) != 3 {
			t.Errorf("the first resync lists %d of 3 items, post %v", len(items), post)
		}
		// Once reported, a start is not owed again.
		s.causes()
		in.Apply(t.Context(), set(hello), feed.Reason{Cause: feed.WatchSet})
		time.Sleep(5 * time.Second)
		if got := s.causes(); !slices.Equal(got, []feed.Cause{feed.WatchSet}) {
			t.Errorf("resyncs %v after a later change", got)
		}
	})
}

func TestEcho(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, s := fakeaws.New(), &sink{}
		a := start(t, f, nil)
		a.Input("prod", s).Apply(t.Context(), set(hello), startup)
		updateFunction(t, f, "hello", 0, "userIdentity", map[string]any{
			"type": "AssumedRole", "arn": "arn:aws:sts::111122223333:assumed-role/turf/run-1",
			"sessionContext": map[string]any{"sessionIssuer": map[string]any{"type": "Role", "arn": turfRun}},
		})
		time.Sleep(20 * time.Second)
		got := s.take()
		if len(got) != 1 || !got[0].Echo || got[0].ResourceVersion != "" ||
			!slices.Equal(got[0].Managers, []string{"arn:aws:sts::111122223333:assumed-role/turf/run-1"}) {
			t.Errorf("signals %+v, want one echo with no version", got)
		}
	})
}

// A restarted watcher reads the last hour again, and the versions that the
// engine answers say what it was told.
func TestRestart(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, s := fakeaws.New(), &sink{}
		now := time.Now()
		stamp := func(ago time.Duration) string { return now.Add(-ago).UTC().Format(time.RFC3339) }
		updateFunction(t, f, "hello", 0, "eventTime", stamp(2*time.Hour))
		updateFunction(t, f, "hello", 0, "eventTime", stamp(30*time.Minute))
		told := updateFunction(t, f, "hello", 0, "eventTime", stamp(20*time.Minute))
		updateFunction(t, f, "other", 0, "eventTime", stamp(20*time.Minute))
		// Older than what the engine was told, and it arrives late.
		updateFunction(t, f, "hello", time.Minute, "eventTime", stamp(21*time.Minute))
		newer := updateFunction(t, f, "hello", 2*time.Minute, "eventTime", stamp(time.Minute))

		ws := set(hello, other)
		ws.Items[0].ResourceVersion = stamp(20*time.Minute) + "/" + told
		ws.Items[1].ResourceVersion = "not one of ours"
		a := start(t, f, nil)
		a.Input("prod", s).Apply(t.Context(), ws, startup)
		time.Sleep(30 * time.Second)
		wantSignals(t, s, other)
		time.Sleep(10 * time.Minute)
		if got := s.take(); len(got) != 1 || !strings.HasSuffix(got[0].ResourceVersion, newer) {
			t.Errorf("signals %+v, want the newer one", got)
		}
	})
}

// An object's first changes can arrive before the watch set has it. A burst of
// new objects costs one rewind a minute.
func TestNewItems(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, s := fakeaws.New(), &sink{}
		a := start(t, f, nil)
		in := a.Input("prod", s)
		in.Apply(t.Context(), set(hello), startup)
		time.Sleep(time.Hour)
		updateFunction(t, f, "hello", 0)
		var ids []string
		for i := range 12 {
			name := fmt.Sprintf("new-%02d", i)
			ids = append(ids, strings.ReplaceAll(other, "other", name))
			updateFunction(t, f, name, 0)
			updateFunction(t, f, name, 0, "eventTime", time.Now().Add(-30*time.Minute).UTC().Format(time.RFC3339))
		}
		time.Sleep(5 * time.Minute)
		wantSignals(t, s, hello)

		lookups := f.Calls().Lookups[west]
		for i := range ids {
			in.Apply(t.Context(), set(append([]string{hello}, ids[:i+1]...)...), feed.Reason{Cause: feed.WatchSet})
			time.Sleep(5 * time.Second)
		}
		time.Sleep(time.Minute)
		// Not hello again, and not what is past the window.
		wantSignals(t, s, ids...)
		// Two minutes: eight polls, two rewinds, and perhaps a re-read.
		if n := f.Calls().Lookups[west] - lookups; n > 12 {
			t.Errorf("%d requests in two minutes", n)
		}
	})
}

// A new object in a busy region: the last ten minutes are read again, which
// takes more than a minute there. The region stays in sight meanwhile, so
// nothing becomes uncovered and the watcher stays ready.
func TestBusyRegionStaysInSightWhileReplaying(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, s := fakeaws.New(), &sink{}
		a := start(t, f, nil)
		in := a.Input("prod", s)
		in.Apply(t.Context(), set(hello), startup)
		time.Sleep(5 * time.Second)
		busy := func(d time.Duration) {
			t.Helper()
			for range int(d / time.Second) {
				for range 5 {
					updateFunction(t, f, "unmanaged", 0)
				}
				time.Sleep(time.Second)
				if err := in.Ready(); err != nil {
					t.Fatalf("not ready: %v", err)
				}
			}
		}
		busy(3 * time.Minute)
		updateFunction(t, f, "other", 0)
		busy(9 * time.Minute)
		if got := s.causes(); !slices.Equal(got, []feed.Cause{feed.Startup}) {
			t.Errorf("resyncs %v", got)
		}

		in.Apply(t.Context(), set(hello, other), feed.Reason{Cause: feed.WatchSet})
		busy(time.Minute)
		if len(s.take()) > 0 {
			t.Fatal("the ten minutes were read within a minute: the test does not test a long replay")
		}
		busy(3 * time.Minute)
		wantSignals(t, s, other)
		if got := s.causes(); !slices.Equal(got, []feed.Cause{feed.WatchSet}) {
			t.Errorf("resyncs %v", got)
		}
		if items, post := in.Resync(t.Context(), feed.ResyncRequest{}); post || len(items) > 0 {
			t.Errorf("a resync lists %v", items)
		}
	})
}

func TestResyncReplaysWhatWasDropped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, s, s2 := fakeaws.New(), &sink{}, &sink{}
		a := start(t, f, nil)
		in, in2 := a.Input("prod", s), a.Input("dr", s2)
		in.Apply(t.Context(), set(hello), startup)
		in2.Apply(t.Context(), set(hello), startup)
		updateFunction(t, f, "hello", 0)
		time.Sleep(3 * time.Hour)
		lost := time.Now().Truncate(time.Second)
		updateFunction(t, f, "hello", 0)
		time.Sleep(3 * time.Hour)
		wantSignals(t, s, hello, hello)
		wantSignals(t, s2, hello, hello)

		if items, post := in.Resync(t.Context(), feed.ResyncRequest{}); post || len(items) > 0 {
			t.Errorf("a resync with vpc lost: %v %v", items, post)
		}
		time.Sleep(time.Minute)
		wantSignals(t, s)

		if _, post := in.Resync(t.Context(), feed.ResyncRequest{Dropped: 1, Since: lost}); post {
			t.Error("posted, with vpc uncovered")
		}
		time.Sleep(time.Minute)
		if got := s.take(); len(got) != 1 || !got[0].ObservedAt.Equal(lost) {
			t.Errorf("replayed %+v", got)
		}
		// The other source lost vpc and hears vpc, though its event is
		// older than it remembers.
		wantSignals(t, s2)
	})
}

// What was signalled lately is remembered, until it is said to be lost. The
// engine never heard of its version then.
func TestResyncForgetsWhatWasLost(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, s := fakeaws.New(), &sink{}
		a := start(t, f, nil)
		in := a.Input("prod", s)
		ws := set(hello)
		ws.Items[0].ResourceVersion = "2000-01-01T00:00:00Z/told"
		in.Apply(t.Context(), ws, startup)
		time.Sleep(10 * time.Minute)
		first := time.Now()
		updateFunction(t, f, "hello", 0)
		time.Sleep(time.Minute)
		second := time.Now()
		updateFunction(t, f, "hello", 0)
		time.Sleep(time.Minute)
		wantSignals(t, s, hello, hello)

		// Out of sight, so that the resync says which version it knows.
		f.Deny(west)
		time.Sleep(20 * time.Second)
		in.Resync(t.Context(), feed.ResyncRequest{})
		f.Deny()
		time.Sleep(time.Minute)
		items, _ := in.Resync(t.Context(), feed.ResyncRequest{})
		if len(items) != 1 || !versionTime(items[0].ResourceVersion).Equal(second) {
			t.Errorf("in sight again: %+v", items)
		}
		items, _ = in.Resync(t.Context(), feed.ResyncRequest{Dropped: 1, Since: second})
		if len(items) != 1 || items[0].ResourceVersion != "2000-01-01T00:00:00Z/told" {
			t.Errorf("after a loss: %+v", items)
		}
		time.Sleep(time.Minute)
		if got := s.take(); len(got) != 1 || !got[0].ObservedAt.Equal(second) {
			t.Errorf("replayed %+v, and the first was at %v", got, first)
		}
	})
}

func TestUncovered(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, s := fakeaws.New(), &sink{}
		f.Deny(east)
		a := start(t, f, nil)
		in := a.Input("prod", s)
		in.Apply(t.Context(), set(hello, foreign, vpc, role, `[]`), startup)
		time.Sleep(5 * time.Second)
		if c := s.causes(); !slices.Equal(c, []feed.Cause{feed.Startup}) {
			t.Errorf("resyncs %v", c)
		}
		resync := func(why ...feed.Reason) map[string]string {
			items, post := in.Resync(t.Context(), feed.ResyncRequest{Reasons: why})
			out := map[string]string{}
			for _, it := range items {
				out[it.IdentityJSON] = it.Reason
				if !it.Uncovered {
					out[it.IdentityJSON] = "in sight at " + it.ResourceVersion
				}
				if it.Absent || it.Uncovered && it.ResourceVersion != "" {
					t.Errorf("item %+v", it)
				}
			}
			if post != (len(items) > 0) {
				t.Errorf("post %v with %d items", post, len(items))
			}
			return out
		}
		want := map[string]string{
			foreign: "another account", vpc: "no rule for aws_example", `[]`: "the identity is not a JSON object",
			role: "AWS denies the watcher the CloudTrail event history of us-east-1",
		}
		if got := resync(); !maps.Equal(got, want) {
			t.Errorf("resync %v\nwant   %v", got, want)
		}
		// The engine may hold what a watcher before this one could not see, so
		// the first report has the rest too.
		first := maps.Clone(want)
		first[hello] = "in sight at "
		if got := resync(startup); !maps.Equal(got, first) {
			t.Errorf("the first resync %v\nwant             %v", got, first)
		}
		if n := f.Calls().Lookups["eu-west-1"]; n != 0 {
			t.Error("read another account's region")
		}
		// The rest is watched, and the watcher is not ready.
		if err := in.Watching(); err != nil {
			t.Errorf("not watching: %v", err)
		}
		if err := in.Ready(); err == nil || !strings.Contains(err.Error(), east) {
			t.Errorf("ready: %v", err)
		}

		// With no region in sight, nothing is watched.
		f.Deny(east, west)
		time.Sleep(20 * time.Second)
		if err := in.Watching(); err == nil || !strings.Contains(err.Error(), "denies") {
			t.Errorf("Watching = %v, want denied", err)
		}
		if c := s.causes(); !slices.Equal(c, []feed.Cause{feed.ListFailed}) {
			t.Errorf("resyncs %v", c)
		}
		want[hello] = "AWS denies the watcher the CloudTrail event history of us-west-2"
		if got := resync(); !maps.Equal(got, want) {
			t.Errorf("resync %v\nwant   %v", got, want)
		}

		// Allowed again, the items are in sight at the version last known.
		at := time.Now().UTC().Format(time.RFC3339)
		id := updateFunction(t, f, "hello", 0)
		f.Deny()
		time.Sleep(90 * time.Second)
		wantSignals(t, s, hello)
		if in.Watching() != nil || in.Ready() != nil {
			t.Errorf("after the grant: %v, %v", in.Watching(), in.Ready())
		}
		if c := s.causes(); len(c) == 0 || c[len(c)-1] != feed.Relist {
			t.Errorf("resyncs %v", c)
		}
		want[hello], want[role] = "in sight at "+at+"/"+id, "in sight at "
		for range 2 { // again, since a report may not get through
			if got := resync(); !maps.Equal(got, want) {
				t.Errorf("resync %v\nwant   %v", got, want)
			}
		}

		in.Apply(t.Context(), set(param), feed.Reason{Cause: feed.WatchSet})
		if got := resync(); len(got) != 0 {
			t.Errorf("resync %v", got)
		}
	})
}

// A region that fails in another way is given a minute.
func TestUnreadableRegion(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, s := fakeaws.New(), &sink{}
		a := start(t, f, func(c *Config) {
			c.Tail.Client = func(r string) trail.LookupAPI {
				if r == east {
					return failing{}
				}
				return f.Trail(r)
			}
		})
		in := a.Input("prod", s)
		in.Apply(t.Context(), set(hello, role), startup)
		time.Sleep(5 * time.Second)
		items, _ := in.Resync(t.Context(), feed.ResyncRequest{})
		if len(items) != 1 || items[0].Object != object(role) || !strings.Contains(items[0].Reason, "cannot be read") || strings.Contains(items[0].Reason, "route") {
			t.Errorf("items %+v", items)
		}
	})
}

type failing struct{}

func (failing) LookupEvents(context.Context, *cloudtrail.LookupEventsInput, ...func(*cloudtrail.Options)) (*cloudtrail.LookupEventsOutput, error) {
	return nil, errors.New("no route to host")
}

// Resource types that share an identity are watched, versioned and covered each
// for itself.
func TestTypesOfOneIdentity(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const (
			bucket = `{"account_id":"111122223333","bucket":"b","region":"us-west-2"}`
			web    = `{"account_id":"111122223333","name":"web","region":"us-west-2"}`
		)
		of := func(typ, identity string) watcher.Object {
			return watcher.Object{ResourceType: typ, IdentityJSON: identity}
		}
		policy, block, versioning := of("aws_s3_bucket_policy", bucket), of("aws_s3_bucket_public_access_block", bucket), of("aws_s3_bucket_versioning", bucket)
		// A widget has no rule, and no more to do with a parameter than its name.
		parameter, widget := of("aws_ssm_parameter", web), of("aws_example_widget", web)

		f, s := fakeaws.New(), &sink{}
		in := start(t, f, nil).Input("prod", s)
		wrote := func(source, name string, request map[string]any) string {
			return call(t, f, 0, "eventSource", source+".amazonaws.com", "eventName", name, "requestParameters", request)
		}
		// expect takes the signals, each of them for this event.
		expect := func(event string, want ...watcher.Object) {
			t.Helper()
			time.Sleep(30 * time.Second)
			got := map[watcher.Object]bool{}
			for _, x := range s.take() {
				if got[x.Object] || !strings.HasSuffix(x.ResourceVersion, "/"+event) {
					t.Errorf("signalled %+v, want event %s once", x, event)
				}
				got[x.Object] = true
			}
			if len(got) != len(want) || slices.ContainsFunc(want, func(o watcher.Object) bool { return !got[o] }) {
				t.Errorf("signalled %v, want %v", got, want)
			}
		}
		ws := setOf(policy, block, widget, parameter)
		in.Apply(t.Context(), ws, startup)
		time.Sleep(5 * time.Second)
		items, _ := in.Resync(t.Context(), feed.ResyncRequest{})
		if want := []watcher.ResyncItem{{Object: widget, Uncovered: true, Reason: "no rule for aws_example_widget"}}; !slices.Equal(items, want) {
			t.Errorf("resync %+v, want %+v", items, want)
		}

		expect(wrote("ssm", "PutParameter", map[string]any{"name": "web"}), parameter)
		expect(wrote("s3", "PutBucketPolicy", map[string]any{"bucketName": "b"}), policy)
		expect(wrote("s3", "PutBucketVersioning", map[string]any{"bucketName": "b"}))
		changed := wrote("s3", "DeleteBucket", map[string]any{"bucketName": "b"})
		at := time.Now().UTC().Format(time.RFC3339)
		expect(changed, policy, block)

		// Another type of the same bucket joins. What was read of the bucket just
		// before is news for it alone, and the engine's version of one type says
		// nothing about another.
		ws = setOf(policy, block, versioning, widget, parameter)
		ws.Items[0].ResourceVersion = at + "/" + changed
		in.Apply(t.Context(), ws, feed.Reason{Cause: feed.WatchSet})
		time.Sleep(30 * time.Second)
		var events []string
		for _, x := range s.take() {
			if x.Object != versioning {
				t.Errorf("signalled %+v again", x)
			}
			events = append(events, x.ResourceVersion)
		}
		slices.Sort(events)
		if len(events) != 2 || !strings.HasSuffix(events[1], "/"+changed) {
			t.Errorf("the new type was told of %v, want its two calls", events)
		}
	})
}

// A call that the rules miss is logged once, by name.
func TestMissingRules(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, s := fakeaws.New(), &sink{}
		var log bytes.Buffer
		a := start(t, f, func(c *Config) {
			c.Logger = slog.New(slog.NewTextHandler(&log, &slog.HandlerOptions{Level: slog.LevelDebug}))
			c.Ignore = []string{"lambda.amazonaws.com:UpdateFunctionCode20150331v2"}
		})
		a.Input("prod", s).Apply(t.Context(), set(hello), startup)
		time.Sleep(5 * time.Second)
		for range 3 {
			call(t, f, 0, "eventSource", "lambda.amazonaws.com", "eventName", "ReinventFunction", "requestParameters", map[string]any{"functionName": "hunter2"})
		}
		call(t, f, 0, "eventSource", "lambda.amazonaws.com", "eventName", "UpdateAlias20150331", "requestParameters", map[string]any{"alias": "hunter2"})
		call(t, f, 0, "eventSource", "lambda.amazonaws.com", "eventName", "UpdateFunctionCode20150331v2", "requestParameters", map[string]any{"functionName": "hello"})
		call(t, f, 0, "eventSource", "example.amazonaws.com", "eventName", "CreateWidget")
		// A call that is known not to name its object in this form.
		call(t, f, 0, "eventSource", "ssm.amazonaws.com", "eventName", "DeleteAssociation", "requestParameters", map[string]any{"name": "hunter2", "instanceId": "i-1"})
		// A call whose rules find an object of another kind where they look.
		call(t, f, 0, "eventSource", "eks.amazonaws.com", "eventName", "TagResource", "requestParameters",
			map[string]any{"resourceArn": "arn:aws:eks:us-west-2:111122223333:capability/hunter2/argocd/c-1"})
		// The same call in another form that the rules know, and then in one
		// that they do not: each is logged, the last as a miss.
		call(t, f, 0, "eventSource", "eks.amazonaws.com", "eventName", "TagResource", "requestParameters",
			map[string]any{"resourceArn": "arn:aws:eks:us-west-2:111122223333:eks-anywhere-subscription/hunter2"})
		call(t, f, 0, "eventSource", "eks.amazonaws.com", "eventName", "TagResource", "requestParameters",
			map[string]any{"resourceArn": "arn:aws:eks:us-west-2:111122223333:widget/hunter2"})
		// Calls that write what no rule covers, and one that changes nothing.
		for range 2 {
			call(t, f, 0, "eventSource", "ecs.amazonaws.com", "eventName", "CreateTaskSet", "requestParameters", map[string]any{"service": "hunter2"})
		}
		call(t, f, 0, "eventSource", "ecs.amazonaws.com", "eventName", "RunTask", "requestParameters", map[string]any{"cluster": "hunter2"})
		time.Sleep(20 * time.Second)
		wantSignals(t, s)
		for outcome, n := range map[string]float64{"no_rule": 3, "unnamed": 5, "not_mapped": 2, "ignored": 2, "other_service": 1, "unmatched": 0} {
			if got := testutil.ToFloat64(a.cfg.Metrics.events.WithLabelValues(west, outcome)); got != n {
				t.Errorf("%s: %v, want %v", outcome, got, n)
			}
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		out := log.String()
		if strings.Count(out, "ReinventFunction") != 1 || strings.Count(out, "UpdateAlias20150331") != 1 || strings.Contains(out, "hunter2") || strings.Contains(out, "CreateQueue") {
			t.Errorf("log %s", out)
		}
		// Nobody is asked to report what the rules know, and a call in a form
		// that they do not know is reported even after one that they do.
		if strings.Count(out, "please report it") != 3 || strings.Count(out, "DeleteAssociation") != 1 || strings.Count(out, "TagResource") != 3 ||
			strings.Count(out, `form="request.resourceArn capability/"`) != 1 || strings.Count(out, `form="request.resourceArn eks-anywhere-subscription/"`) != 1 {
			t.Errorf("log %s", out)
		}
		// What no rule covers is logged once, at debug, with the reason; what
		// changes nothing is not logged.
		if strings.Count(out, "level=DEBUG msg=\"a call writes something that no rule covers\" call=ecs.amazonaws.com:CreateTaskSet why=") != 1 ||
			strings.Contains(out, "RunTask") {
			t.Errorf("log %s", out)
		}
	})
}

// logBuffer is a log that a test reads while the account writes it.
type logBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (l *logBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.Write(p)
}

func (l *logBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.String()
}

// Nothing is watched or reported until the account is known.
func TestTheAccountIsAskedUntilItAnswers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, s := fakeaws.New(), &sink{}
		down := errors.New("not authorized to assume arn:aws:iam::111122223333:role/turf-watcher")
		tries := 0
		var log logBuffer
		a := start(t, f, func(c *Config) {
			c.Logger = slog.New(slog.NewTextHandler(&log, nil))
			ask := c.Identify
			c.Identify = func(ctx context.Context) (Identity, error) {
				if tries++; tries <= 4 {
					return Identity{}, down
				}
				return ask(ctx)
			}
		})
		in := a.Input("prod", s)
		if in.Watching() == nil {
			t.Error("watching before anything")
		}
		in.Apply(t.Context(), set(hello, foreign), startup)
		updateFunction(t, f, "hello", 0)
		time.Sleep(10 * time.Second)
		// A probe answers with these. The log has what AWS said, and they do not.
		for _, err := range []error{in.Watching(), in.Ready()} {
			if err == nil || strings.Contains(err.Error(), "arn:") {
				t.Errorf("not watching, not ready: %v", err)
			}
		}
		if !strings.Contains(log.String(), down.Error()) {
			t.Errorf("log %s", log.String())
		}
		// A loss told of meanwhile is not forgotten.
		early := time.Now().Add(-5 * time.Hour)
		updateFunction(t, f, "hello", 0, "eventTime", early.UTC().Format(time.RFC3339))
		if _, post := in.Resync(t.Context(), feed.ResyncRequest{Dropped: 1, Since: early}); post || len(s.causes()) > 0 {
			t.Error("reported before the account is known")
		}
		time.Sleep(20 * time.Second)
		wantSignals(t, s, hello, hello)
		if c := s.causes(); !slices.Equal(c, []feed.Cause{feed.Startup}) {
			t.Errorf("resyncs %v", c)
		}
		if err := in.Watching(); err != nil {
			t.Error(err)
		}
	})
}

// While the engine refuses a source, its regions are not read. What happened
// meanwhile is read when it answers again.
func TestStopAndApply(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, s, s2 := fakeaws.New(), &sink{}, &sink{}
		a := start(t, f, func(c *Config) { c.Tail.MaxReplay = 5 * time.Hour })
		in, in2 := a.Input("prod", s), a.Input("dr", s2)
		in.Apply(t.Context(), set(hello), startup)
		in2.Apply(t.Context(), set(role), startup)
		updateFunction(t, f, "hello", 0)
		time.Sleep(10 * time.Minute)
		// Made before the stop, and it arrives after.
		updateFunction(t, f, "hello", 3*time.Minute)
		// Not in the instant of a poll, which would be counted or not.
		time.Sleep(time.Minute + 500*time.Millisecond)
		wantSignals(t, s, hello)
		in.Stop()
		if in.Watching() == nil {
			t.Error("watching after Stop")
		}
		n := f.Calls().Lookups[west]
		time.Sleep(2 * time.Hour)
		updateFunction(t, f, "hello", 0)
		time.Sleep(2 * time.Hour)
		if f.Calls().Lookups[west] != n {
			t.Error("a region that no source needs is read")
		}
		if f.Calls().Lookups[east] == 0 || in2.Watching() != nil {
			t.Error("the other source stopped too")
		}
		in.Apply(t.Context(), set(hello), startup)
		time.Sleep(time.Minute)
		wantSignals(t, s, hello, hello)

		in.Stop()
		updateFunction(t, f, "hello", 0)
		time.Sleep(8 * time.Hour)
		updateFunction(t, f, "hello", 0)
		in.Apply(t.Context(), set(hello), startup)
		time.Sleep(2 * time.Minute)
		wantSignals(t, s, hello) // the other is past MaxReplay
	})
}

// A rewind for one source makes the next one in its region wait, for up to a
// minute. What the other source is owed is not forgotten as too old meanwhile.
func TestAReplayWaitsForAnotherSourcesRewind(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, s := fakeaws.New(), &sink{}
		a := start(t, f, nil)
		in, in2 := a.Input("prod", &sink{}), a.Input("dr", s)
		in.Apply(t.Context(), set(other), startup)
		in2.Apply(t.Context(), set(hello), startup)
		time.Sleep(time.Hour)
		// The engine refuses the second source for three hours.
		in2.Stop()
		time.Sleep(30 * time.Minute)
		updateFunction(t, f, "hello", 0)
		time.Sleep(2*time.Hour + 30*time.Minute + 10*time.Second)

		// A new object: the last ten minutes are read again, at once.
		in.Apply(t.Context(), set(other, strings.ReplaceAll(other, "other", "another")), feed.Reason{Cause: feed.WatchSet})
		time.Sleep(5 * time.Second)
		in2.Apply(t.Context(), set(hello), startup)
		time.Sleep(2 * time.Minute)
		wantSignals(t, s, hello)
	})
}

// The engine takes a source again and refuses it at once, before what it missed
// was read. That is read the next time, and so is what the feed said it lost
// just before a refusal.
func TestAReplayOutlastsAStop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, s := fakeaws.New(), &sink{}
		a := start(t, f, nil)
		a.Input("prod", &sink{}).Apply(t.Context(), set(other), startup)
		in := a.Input("dr", s)
		in.Apply(t.Context(), set(hello), startup)
		time.Sleep(time.Hour)
		in.Stop()
		time.Sleep(30 * time.Minute)
		updateFunction(t, f, "hello", 0)
		time.Sleep(2*time.Hour + 30*time.Minute)

		in.Apply(t.Context(), set(hello), startup)
		in.Stop()
		time.Sleep(10 * time.Second)
		wantSignals(t, s)
		in.Apply(t.Context(), set(hello), startup)
		time.Sleep(2 * time.Minute)
		wantSignals(t, s, hello)

		lost := time.Now()
		updateFunction(t, f, "hello", 0)
		time.Sleep(2 * time.Hour)
		wantSignals(t, s, hello)
		in.Resync(t.Context(), feed.ResyncRequest{Dropped: 1, Since: lost})
		in.Stop()
		time.Sleep(10 * time.Second)
		wantSignals(t, s)
		in.Apply(t.Context(), set(hello), startup)
		time.Sleep(2 * time.Minute)
		wantSignals(t, s, hello)
	})
}

// A replay that was read is no longer owed. A source that is refused after it
// starts the next time where reading had got to, and not at the replay again.
func TestStopAfterTheReplayWasRead(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, s := fakeaws.New(), &sink{}
		a := start(t, f, nil)
		a.Input("prod", &sink{}).Apply(t.Context(), set(other), startup)
		in := a.Input("dr", s)
		in.Apply(t.Context(), set(hello), startup)
		time.Sleep(time.Hour)
		in.Stop()
		updateFunction(t, f, "hello", 0)
		// Three hours are replayed, in a moment. The input looks once a minute
		// at what it is owed, and the Stop comes before that.
		time.Sleep(3*time.Hour + 5*time.Second)
		in.Apply(t.Context(), set(hello), startup)
		time.Sleep(20 * time.Second)
		wantSignals(t, s, hello)
		in.Stop()

		a.mu.Lock()
		defer a.mu.Unlock()
		if ago := time.Since(in.resume); ago < 10*time.Minute || ago > 11*time.Minute {
			t.Errorf("the next watch set starts %v back, want the ten minutes that events may take to arrive", ago)
		}
	})
}

// A source that starts while another has been reading for long is told of the
// last hour too.
func TestALaterSource(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, s, s2 := fakeaws.New(), &sink{}, &sink{}
		a := start(t, f, nil)
		a.Input("prod", s).Apply(t.Context(), set(hello), startup)
		in2 := a.Input("dr", s2)
		time.Sleep(3 * time.Hour)
		updateFunction(t, f, "hello", 0)
		time.Sleep(50 * time.Minute)
		in2.Apply(t.Context(), set(hello), startup)
		time.Sleep(time.Minute)
		wantSignals(t, s, hello)
		wantSignals(t, s2, hello)
	})
}

func TestMemoryIsBounded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, s := fakeaws.New(), &sink{}
		a := start(t, f, nil)
		in := a.Input("prod", s)
		in.Apply(t.Context(), set(hello), startup)
		for range 60 * 3 {
			updateFunction(t, f, "hello", 0)
			time.Sleep(time.Minute)
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		if n := len(in.items[object(hello)].signalled); n < 70 || n > 80 {
			t.Errorf("%d events remembered, want 75 minutes' worth", n)
		}
	})
}

func TestMetrics(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f, s := fakeaws.New(), &sink{}
		reg := prometheus.NewRegistry()
		a := start(t, f, func(c *Config) { c.Metrics = NewMetrics(reg) })
		ws := set(hello)
		ws.Items[0].ResourceVersion = time.Now().UTC().Format(time.RFC3339) + "/x"
		updateFunction(t, f, "hello", 0, "eventTime", time.Now().Add(-time.Minute).UTC().Format(time.RFC3339)) // known
		a.Input("prod", s).Apply(t.Context(), ws, startup)
		time.Sleep(2 * time.Second)
		updateFunction(t, f, "hello", 0)
		updateFunction(t, f, "unmanaged", 0)
		updateFunction(t, f, "hello", 0, "errorCode", "Throttled")
		call(t, f, 0, "eventSource", "ssm.amazonaws.com", "eventName", "UpdateInstanceInformation")
		time.Sleep(14 * time.Second)
		f.Deny(west)
		time.Sleep(60 * time.Second)
		want := `
# HELP turf_watcher_aws_region_behind 1 while some of the region's event history is still unread or is being read again, 0 otherwise.
# TYPE turf_watcher_aws_region_behind gauge
turf_watcher_aws_region_behind{region="us-west-2"} 0
# HELP turf_watcher_aws_region_poll_age_seconds Seconds since the region's last successful poll began, or since the region was first needed if there was none.
# TYPE turf_watcher_aws_region_poll_age_seconds gauge
turf_watcher_aws_region_poll_age_seconds{region="us-west-2"} 61
`
		if err := testutil.GatherAndCompare(reg, strings.NewReader(want), "turf_watcher_aws_region_behind", "turf_watcher_aws_region_poll_age_seconds"); err != nil {
			t.Error(err)
		}
		for outcome, n := range map[string]float64{"delivered": 1, "known": 1, "unmatched": 1, "ignored": 1, "failed": 1} {
			if got := testutil.ToFloat64(a.cfg.Metrics.events.WithLabelValues(west, outcome)); got != n {
				t.Errorf("%s: %v, want %v", outcome, got, n)
			}
		}
	})
}
