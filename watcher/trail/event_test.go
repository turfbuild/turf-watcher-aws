package trail

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"testing"
)

func fixtureRecords(t *testing.T) []record {
	t.Helper()
	b, err := os.ReadFile("testdata/events.json")
	if err != nil {
		t.Fatal(err)
	}
	var bodies []json.RawMessage
	if err := json.Unmarshal(b, &bodies); err != nil {
		t.Fatal(err)
	}
	var out []record
	for _, body := range bodies {
		r, err := decodeRecord(string(body))
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	return out
}

func TestFixturesDropped(t *testing.T) {
	for _, r := range fixtureRecords(t) {
		want := Drop("")
		switch {
		case r.ErrorCode != "":
			want = Failed
		case r.EventName == "ConsoleLogin":
			want = Ignored
		}
		if got := r.drop(); got != want {
			t.Errorf("%s (error %q) dropped %q, want %q", r.EventName, r.ErrorCode, got, want)
		}
	}
}

func TestDrop(t *testing.T) {
	tests := []struct {
		name, body string
		want       bool
	}{
		{"a write", `{"eventType":"AwsApiCall","readOnly":false}`, false},
		{"a read", `{"eventType":"AwsApiCall","readOnly":true}`, true},
		{"a read, as text", `{"eventType":"AwsApiCall","readOnly":"true"}`, true},
		{"a failure", `{"eventType":"AwsApiCall","errorCode":"AccessDenied"}`, true},
		{"a service's own event", `{"eventType":"AwsServiceEvent","eventSource":"ec2.amazonaws.com","eventName":"DeleteVpcResourceDeletion"}`, false},
		{"a console action", `{"eventType":"AwsConsoleAction"}`, false},
		{"a type from the future", `{"eventType":"AwsNewThing"}`, false},
		{"a sign-in", `{"eventType":"AwsConsoleSignIn"}`, true},
		{"a role switch", `{"eventType":"AwsServiceEvent","eventSource":"signin.amazonaws.com","eventName":"SwitchRole"}`, true},
		{"an insight", `{"eventType":"AwsCloudTrailInsight"}`, true},
	}
	for _, tt := range tests {
		r, err := decodeRecord(tt.body)
		if err != nil {
			t.Fatal(err)
		}
		if got := r.drop() != ""; got != tt.want {
			t.Errorf("%s: dropped %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestCallers(t *testing.T) {
	const (
		account  = "arn:aws:iam::111122223333:"
		provider = account + "oidc-provider/token.actions.githubusercontent.com"
	)
	callers := map[string]Caller{}
	for _, r := range fixtureRecords(t) {
		e, err := r.event()
		if err != nil {
			t.Fatal(err)
		}
		callers[e.Name+" "+r.ErrorCode] = e.Caller
	}
	for name, want := range map[string]Caller{
		"CreateVpc ":                 {Principal: account + "root"},
		"DeleteVpcResourceDeletion ": {InvokedBy: "ec2.amazonaws.com"},
		"CreateGrant ":               {Principal: account + "user/example-deployer", InvokedBy: "lambda.amazonaws.com"},
		"UpdateFunctionCode20150331v2 ": {
			Principal:         "arn:aws:sts::111122223333:assumed-role/example-pipelines-staging/run-1",
			Role:              account + "role/example-pipelines-staging",
			FederatedProvider: provider,
		},
	} {
		if got := callers[name]; got != want {
			t.Errorf("%s: caller %+v, want %+v", name, got, want)
		}
	}

	session := callers["UpdateFunctionCode20150331v2 "]
	// The session's ARN drops the path that the role's ARN has.
	withPath := Caller{
		Principal: "arn:aws:sts::111122223333:assumed-role/deployer/s1",
		Role:      account + "role/ci/deployer",
	}
	tests := []struct {
		name   string
		caller Caller
		own    []string
		want   bool
	}{
		{"a role's session", session, []string{account + "role/example-pipelines-staging"}, true},
		{"another role", session, []string{account + "role/example-pipelines"}, false},
		{"one session", session, []string{session.Principal}, true},
		{"another session", session, []string{session.Principal + "0"}, false},
		{"the provider", session, []string{account + "user/x", provider}, true},
		{"another provider", session, []string{account + "oidc-provider/example.com"}, false},
		{"a role with a path", withPath, []string{account + "role/ci/deployer"}, true},
		{"the same role without its path", withPath, []string{account + "role/deployer"}, false},
		{"a user", callers["CreateGrant "], []string{account + "user/example-deployer"}, true},
		{"a service", callers["DeleteVpcResourceDeletion "], []string{"", account + "root"}, false},
		{"no list", session, nil, false},
	}
	for _, tt := range tests {
		if got := tt.caller.Matches(tt.own); got != tt.want {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestEventPrintsNoContent(t *testing.T) {
	r, err := decodeRecord(`{"eventID":"e1","eventTime":"2026-11-20T07:07:17Z","requestParameters":{"password":"hunter2"},"additionalEventData":{"secret":"hunter3"}}`)
	if err != nil {
		t.Fatal(err)
	}
	e, err := r.event()
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	slog.New(slog.NewTextHandler(&b, nil)).Info("x", "event", e)
	slog.New(slog.NewJSONHandler(&b, nil)).Info("x", "event", e, "request", e.Request, "additional", e.Additional)
	_, _ = fmt.Fprintf(&b, "%v %+v %#v", e, e, e)
	if s := b.String(); !strings.Contains(s, "e1") || strings.Contains(s, "hunter2") || strings.Contains(s, "hunter3") {
		t.Errorf("log %s", s)
	}
}
