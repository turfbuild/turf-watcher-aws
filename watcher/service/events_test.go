package service

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
)

// objects spells what Resolve answers: "type name=value", with "+" before an
// object of which only a part was named. Without objects it is the outcome.
func objects(t *testing.T, record string) string {
	t.Helper()
	found, outcome := Default.Resolve(event(t, record))
	if outcome != Mapped {
		return string(outcome)
	}
	var out []string
	for _, o := range found {
		s := strings.TrimPrefix(o.Type, "aws_")
		if o.Partial {
			s = "+" + s
		}
		for _, name := range slices.Sorted(maps.Keys(o.Attributes)) {
			s += " " + name + "=" + o.Attributes[name]
		}
		out = append(out, s)
	}
	slices.Sort(out)
	return strings.Join(out, "\n")
}

func lines(s ...string) string { slices.Sort(s); return strings.Join(s, "\n") }

// testEvents checks every real event of a service's testdata: what it wrote,
// and that the rules say which calls were seen. Failed calls are there too, as
// "Name failed", since they name objects in the same way.
func testEvents(t *testing.T, s Service, want map[string]string) {
	t.Helper()
	var records []json.RawMessage
	readJSON(t, "testdata/"+s.name()+".json", &records)
	seen := map[string]bool{}
	left := maps.Clone(want)
	for _, raw := range records {
		var r struct{ EventName, ErrorCode string }
		if err := json.Unmarshal(raw, &r); err != nil {
			t.Fatal(err)
		}
		name := r.EventName
		got := objects(t, string(raw))
		// An event that is known not to name its object in this form still
		// shows how the call is recorded.
		if r.ErrorCode != "" {
			name += " failed"
		} else if got != string(Unnamed) || Default.Known(event(t, string(raw))) != "" {
			seen[s.call(r.EventName)] = true
		}
		w, ok := want[name]
		if !ok {
			t.Errorf("no expectation for %s", name)
			continue
		}
		delete(left, name)
		if got != w {
			t.Errorf("%s wrote\n%s\nwant\n%s", name, got, w)
		}
	}
	for name := range left {
		t.Errorf("no event %s", name)
	}
	for _, r := range s.Rules {
		var should []string
		for _, call := range slices.Concat(r.Calls, r.GoesWith) {
			if seen[call] {
				should = append(should, call)
			}
		}
		slices.Sort(should)
		if !slices.Equal(should, r.Seen) {
			t.Errorf("%s: the rule says that %v were seen, and testdata has %v", r.Type, r.Seen, should)
		}
	}
}

// modelled is a call that no real event was at hand for, written after the
// API's model.
type modelled struct{ name, request, response, want string }

func testModelled(t *testing.T, s Service, calls []modelled) {
	t.Helper()
	for _, c := range calls {
		body := func(s string) string {
			if s == "" {
				return "null"
			}
			return s
		}
		record := fmt.Sprintf(`{"eventID":"e","eventTime":"2026-11-20T07:07:17Z","eventSource":%q,"eventName":%q,
			"awsRegion":"us-west-2","recipientAccountId":"111122223333","requestParameters":%s,"responseElements":%s}`,
			s.Source, c.name, body(c.request), body(c.response))
		if got := objects(t, record); got != c.want {
			t.Errorf("%s %s%s wrote\n%s\nwant\n%s", c.name, c.request, c.response, got, c.want)
		}
	}
}
