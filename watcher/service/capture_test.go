package service

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/turfbuild/turf-watcher-aws/watcher/trail"
)

// Two helpers for a capture (hack/capture/README.md). Both skip unless their variable is set.

// TestCaptureOutcomes prints, for each raw event of a capture, its outcome and the objects it builds:
//
//	CAPTURE_EVENTS=$PWD/hack/capture/run/raw-us-west-2.json CAPTURE_OUT=$PWD/hack/capture/run/outcomes.tsv \
//	  go test ./watcher/service -run TestCaptureOutcomes -count=1
//
// CAPTURE_EVENTS holds the raw events (collect.sh's output), and so does what it prints: keep CAPTURE_OUT
// in the capture's directory, which git ignores. Without CAPTURE_OUT it prints only with -v.
// One line an event: time, source, call, error code, outcome, objects ("+" marks a partial one, "@" its
// region), event ID.
func TestCaptureOutcomes(t *testing.T) {
	f := os.Getenv("CAPTURE_EVENTS")
	if f == "" {
		t.Skip("CAPTURE_EVENTS is not set")
	}
	var raws []string
	readJSON(t, f, &raws)
	out := os.Stdout
	if p := os.Getenv("CAPTURE_OUT"); p != "" {
		var err error
		if out, err = os.Create(p); err != nil {
			t.Fatal(err)
		}
		defer out.Close()
	}
	for _, raw := range raws {
		var r struct {
			EventID, EventSource, EventName, ErrorCode, EventTime string
		}
		_ = json.Unmarshal([]byte(raw), &r)
		src := strings.TrimSuffix(r.EventSource, ".amazonaws.com")
		e, err := trail.Decode(raw)
		if err != nil {
			fmt.Fprintf(out, "%s\t%s\t%s\t%s\tDECODE %v\n", r.EventTime, src, r.EventName, r.ErrorCode, err)
			continue
		}
		found, outcome := Default.Resolve(e)
		var objs []string
		for _, o := range found {
			s := o.Type
			if o.Partial {
				s = "+" + s
			}
			b, _ := json.Marshal(o.Attributes)
			s += string(b)
			if o.Region != "" {
				s += "@" + o.Region
			}
			objs = append(objs, s)
		}
		fmt.Fprintf(out, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", r.EventTime, src, r.EventName, r.ErrorCode, outcome, strings.Join(objs, " | "), r.EventID)
	}
}

// TestCaptureExpectations prints the expectations of a testdata file, in the form testEvents takes,
// to paste into a service's test once each line is checked against the event:
//
//	CAPTURE_EXPECT=kinesis go test ./watcher/service -run TestCaptureExpectations -count=1 -v
func TestCaptureExpectations(t *testing.T) {
	f := os.Getenv("CAPTURE_EXPECT")
	if f == "" {
		t.Skip("CAPTURE_EXPECT is not set")
	}
	var records []json.RawMessage
	readJSON(t, "testdata/"+f+".json", &records)
	for _, raw := range records {
		var r struct{ EventName, ErrorCode string }
		_ = json.Unmarshal(raw, &r)
		name := r.EventName
		if r.ErrorCode != "" {
			name += " failed"
		}
		ls := strings.Split(objects(t, string(raw)), "\n")
		if len(ls) == 1 {
			fmt.Printf("\t\t%q: %q,\n", name, ls[0])
			continue
		}
		fmt.Printf("\t\t%q: lines(\n", name)
		for _, l := range ls {
			fmt.Printf("\t\t\t%q,\n", l)
		}
		fmt.Printf("\t\t),\n")
	}
}
