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
		if o.Region != "" {
			s += " in " + o.Region
		}
		out = append(out, s)
	}
	slices.Sort(out)
	return strings.Join(out, "\n")
}

func lines(s ...string) string { slices.Sort(s); return strings.Join(s, "\n") }

// testEvents checks every real event of a service's testdata: what it wrote,
// and that the rules say which calls were seen. Failed calls are there too, as
// "Name failed", since they name objects in the same way. A rule has seen a
// call when a real event of it that did not fail has an object of the rule's
// type where the rule looks for one.
func testEvents(t *testing.T, s Service, want map[string]string) {
	t.Helper()
	var records []json.RawMessage
	readJSON(t, "testdata/"+s.name()+".json", &records)
	// seen are the calls that each rule built an object from.
	seen := map[*Rule]map[string]bool{}
	left := maps.Clone(want)
	for _, raw := range records {
		var r struct{ EventName, ErrorCode string }
		if err := json.Unmarshal(raw, &r); err != nil {
			t.Fatal(err)
		}
		name := r.EventName
		got := objects(t, string(raw))
		if r.ErrorCode != "" {
			name += " failed"
		} else {
			e, call := event(t, string(raw)), s.call(r.EventName)
			for i := range s.Rules {
				rule := &s.Rules[i]
				if objects, _, _ := rule.build(s.root(e), slices.Contains(rule.GoesWith, call)); len(objects) > 0 && slices.Contains(slices.Concat(rule.Calls, rule.GoesWith), call) {
					if seen[rule] == nil {
						seen[rule] = map[string]bool{}
					}
					seen[rule][call] = true
				}
			}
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
	for i := range s.Rules {
		r := &s.Rules[i]
		var should []string
		for _, call := range slices.Concat(r.Calls, r.GoesWith) {
			if seen[r][call] {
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
