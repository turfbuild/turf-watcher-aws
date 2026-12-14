package trail

import (
	"encoding/json"
	"log/slog"
	"os"
	"strings"
	"testing"
)

func fixtureRecords(t *testing.T) []record {
	t.Helper()
	b, err := os.ReadFile("../testdata/events.json")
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
	// Everything not listed here is delivered.
	dropped := map[string]bool{
		"CreateLogStream":             true,
		"CreateGrant":                 true, // Lambda made it, as the caller
		"RetireGrant":                 true, // one by KMS itself, one by Lambda as the function's role
		"RegisterManagedInstance":     true,
		"SharedSnapshotVolumeCreated": true,
		"ConsoleLogin":                true,
	}
	for _, r := range fixtureRecords(t) {
		want := dropped[r.EventName] || r.ErrorCode != ""
		if got := r.changesNothing(DefaultIgnore()); got != want {
			t.Errorf("%s (error %q) dropped %v, want %v", r.EventName, r.ErrorCode, got, want)
		}
	}
}

func TestChangesNothing(t *testing.T) {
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
		{
			"a person's grant", `{"eventSource":"kms.amazonaws.com","eventName":"CreateGrant","sourceIPAddress":"192.0.2.1",
				"userIdentity":{"type":"IAMUser","arn":"arn:aws:iam::111122223333:user/ada"}}`, false,
		},
		{
			"a service's grant, by address", `{"eventSource":"kms.amazonaws.com","eventName":"CreateGrant",
				"sourceIPAddress":"lambda.amazonaws.com","userIdentity":{"type":"IAMUser"}}`, true,
		},
		{"another service's log stream", `{"eventSource":"example.amazonaws.com","eventName":"CreateLogStream"}`, false},
	}
	for _, tt := range tests {
		r, err := decodeRecord(tt.body)
		if err != nil {
			t.Fatal(err)
		}
		if got := r.changesNothing(DefaultIgnore()); got != tt.want {
			t.Errorf("%s: dropped %v, want %v", tt.name, got, tt.want)
		}
	}
	r := record{EventSource: "logs.amazonaws.com", EventName: "CreateLogStream"}
	if r.changesNothing([]Ignore{}) {
		t.Error("an empty list still drops")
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

func TestEventLogsNoValues(t *testing.T) {
	r, err := decodeRecord(`{"eventID":"e1","eventTime":"2026-11-20T07:07:17Z","requestParameters":{"password":"hunter2"}}`)
	if err != nil {
		t.Fatal(err)
	}
	e, err := r.event()
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	slog.New(slog.NewTextHandler(&b, nil)).Info("x", "event", e)
	slog.New(slog.NewJSONHandler(&b, nil)).Info("x", "event", e, "values", e.Values)
	if s := b.String(); !strings.Contains(s, "e1") || strings.Contains(s, "hunter2") {
		t.Errorf("log %s", s)
	}
}
