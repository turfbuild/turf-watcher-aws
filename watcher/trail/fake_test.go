package trail

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudtrail"
	"github.com/aws/aws-sdk-go-v2/service/cloudtrail/types"
	"github.com/aws/smithy-go"
)

const (
	west = "us-west-2"
	east = "us-east-1"
)

// fakeTrail is the Event history of one region. It answers as LookupEvents
// does: newest first, 50 a page, whole seconds, both ends inclusive. It runs
// on the simulated clock of testing/synctest.
type fakeTrail struct {
	tb     testing.TB
	region string

	mu sync.Mutex
	// events is sorted, newest first, once a request needs it.
	events   []fakeEvent
	sorted   bool
	requests []time.Time
	// ranges are what the requests without a token asked for. A zero end is
	// none.
	ranges []fakeRange
	// fail answers the error of a request, by its number from 0.
	fail func(n int) error
	// empty answers whether a request gets an empty page with a token first.
	empty func(n int) bool
	// expire answers whether a request's token stops being valid, for good.
	// ended says for it whether that request has an end, as a replay's has.
	expire  func(n int) bool
	ended   bool
	expired map[string]bool
	// hang makes requests wait for their context.
	hang bool
}

type fakeRange struct{ from, to time.Time }

func (f *fakeTrail) asked() []fakeRange {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.ranges)
}

type fakeEvent struct {
	id      string
	at      time.Time
	visible time.Time
	body    string
}

// add records a call made at a time, which shows after a delay.
func (f *fakeTrail) add(id string, at time.Time, delay time.Duration) {
	f.addBody(id, at, delay, fmt.Sprintf(`{"eventID":%q,"eventTime":%q,"eventSource":"ec2.amazonaws.com",
		"eventName":"ModifyVpcAttribute","eventType":"AwsApiCall","awsRegion":%q,"recipientAccountId":"111122223333",
		"readOnly":false,"requestParameters":{"vpcId":"vpc-1"}}`, id, at.UTC().Format(time.RFC3339), f.region))
}

func (f *fakeTrail) addBody(id string, at time.Time, delay time.Duration, body string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.events = append(f.events, fakeEvent{id: id, at: at.Truncate(time.Second), visible: at.Add(delay), body: body})
	f.sorted = false
}

func (f *fakeTrail) setFail(fail func(int) error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fail = fail
}

func (f *fakeTrail) setExpire(expire func(int) bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.expire = expire
}

func (f *fakeTrail) requestTimes() []time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.requests)
}

func newerFirst(a, b fakeEvent) int {
	return cmp.Or(b.at.Compare(a.at), cmp.Compare(b.id, a.id))
}

func (f *fakeTrail) LookupEvents(ctx context.Context, in *cloudtrail.LookupEventsInput, opts ...func(*cloudtrail.Options)) (*cloudtrail.LookupEventsOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	now := time.Now()
	n := len(f.requests)
	if n > 0 && now.Sub(f.requests[n-1]) < time.Second {
		f.tb.Errorf("%s: two requests within %v", f.region, now.Sub(f.requests[n-1]))
	}
	f.requests = append(f.requests, now)
	if in.NextToken == nil {
		f.ranges = append(f.ranges, fakeRange{from: aws.ToTime(in.StartTime), to: aws.ToTime(in.EndTime)})
	}

	var o cloudtrail.Options
	for _, opt := range opts {
		opt(&o)
	}
	if _, ok := o.Retryer.(aws.NopRetryer); !ok {
		f.tb.Errorf("%s: the client's own retries are on", f.region)
	}
	if a := in.LookupAttributes; len(a) != 1 || a[0].AttributeKey != types.LookupAttributeKeyReadOnly || *a[0].AttributeValue != "false" {
		f.tb.Errorf("%s: attributes %v", f.region, a)
	}
	if in.EndTime != nil && in.EndTime.Before(*in.StartTime) {
		f.tb.Errorf("%s: the range ends before it starts", f.region)
	}
	if f.hang {
		f.mu.Unlock()
		<-ctx.Done()
		f.mu.Lock()
		return nil, ctx.Err()
	}
	if f.fail != nil {
		if err := f.fail(n); err != nil {
			return nil, err
		}
	}
	if token := aws.ToString(in.NextToken); token != "" {
		if f.ended = in.EndTime != nil; f.expire != nil && f.expire(n) {
			if f.expired == nil {
				f.expired = map[string]bool{}
			}
			f.expired[token] = true
		}
		if f.expired[token] {
			return nil, apiError("InvalidNextTokenException")
		}
	}
	if f.empty != nil && f.empty(n) {
		// The same position again, with no events.
		return &cloudtrail.LookupEventsOutput{NextToken: aws.String("|" + aws.ToString(in.NextToken))}, nil
	}

	if !f.sorted {
		slices.SortFunc(f.events, newerFirst)
		f.sorted = true
	}
	// A token is the time and ID of the last event of the page before, so it
	// holds its place when newer events arrive.
	start := 0
	if token := strings.TrimLeft(aws.ToString(in.NextToken), "|"); token != "" {
		at, id, _ := strings.Cut(token, " ")
		last := fakeEvent{id: id}
		last.at, _ = time.Parse(time.RFC3339, at)
		i, found := slices.BinarySearchFunc(f.events, last, newerFirst)
		if !found {
			f.tb.Errorf("%s: token %q is not one of ours", f.region, token)
		}
		start = i + 1
	}
	var page []fakeEvent
	for _, e := range f.events[start:] {
		if e.at.Before(*in.StartTime) || len(page) > 50 {
			break
		}
		if !e.visible.After(now) && (in.EndTime == nil || !e.at.After(*in.EndTime)) {
			page = append(page, e)
		}
	}
	out := &cloudtrail.LookupEventsOutput{}
	if len(page) > 50 {
		page = page[:50]
		out.NextToken = aws.String(page[49].at.UTC().Format(time.RFC3339) + " " + page[49].id)
	}
	for _, e := range page {
		out.Events = append(out.Events, types.Event{
			EventId: aws.String(e.id), EventTime: aws.Time(e.at), CloudTrailEvent: aws.String(e.body),
		})
	}
	return out, nil
}

func apiError(code string) error { return &smithy.GenericAPIError{Code: code, Message: "refused"} }

// sink counts what a tail delivers.
type sink struct {
	mu   sync.Mutex
	got  map[string]int
	last map[string]time.Time
}

func newSink() *sink { return &sink{got: map[string]int{}, last: map[string]time.Time{}} }

func (s *sink) deliver(e Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.got[e.ID]++
	s.last[e.ID] = time.Now()
}

func (s *sink) count(id string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.got[id]
}

func (s *sink) all() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return maps.Clone(s.got)
}

// onlyOnce checks that exactly these IDs came, each once.
func (s *sink) onlyOnce(t *testing.T, ids []string) {
	t.Helper()
	got := s.all()
	for _, id := range ids {
		if got[id] != 1 {
			t.Errorf("event %s was delivered %d times, want once", id, got[id])
		}
		delete(got, id)
	}
	if len(got) > 0 {
		t.Errorf("delivered as well: %v", got)
	}
}

// startTail runs a tail over fakes until the test ends. Call it inside
// synctest.Test.
func startTail(t *testing.T, cfg Config, regions []string, fakes ...*fakeTrail) (*Tail, *sink) {
	t.Helper()
	s := newSink()
	if cfg.Deliver == nil {
		cfg.Deliver = s.deliver
	}
	cfg.Client = func(region string) LookupAPI {
		i := slices.IndexFunc(fakes, func(f *fakeTrail) bool { return f.region == region })
		return fakes[i]
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.New(slog.DiscardHandler)
	}
	tail, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	tail.SetRegions(regions)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		tail.Run(ctx)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	return tail, s
}
