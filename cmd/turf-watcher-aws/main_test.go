package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/turfbuild/turf-watcher-go/signalstest"
	"github.com/turfbuild/turf-watcher-go/watcher"

	"github.com/turfbuild/turf-watcher-aws/internal/fakeaws"
	"github.com/turfbuild/turf-watcher-aws/watcher/input"
)

func TestFlags(t *testing.T) {
	o, err := parse([]string{"--engine-url", "http://engine", "--source", "prod"})
	if err != nil {
		t.Fatal(err)
	}
	c := o.accountConfig(aws.Config{})
	if !reflect.DeepEqual(*o.providers, []string{"hashicorp/aws"}) || len(c.OwnPrincipals) != 0 || c.Tail.Lookback != time.Hour ||
		c.Tail.PollInterval != 15*time.Second || c.Tail.RereadWindow != 15*time.Minute || c.Tail.RereadInterval != 5*time.Minute ||
		c.Tail.StaleAfter != time.Minute || c.Tail.MaxReplay != 24*time.Hour || len(c.Ignore) != 0 {
		t.Errorf("defaults: providers %v, config %+v", *o.providers, c)
	}

	t.Setenv("TURF_WATCHER_SOURCE", "prod,prod-us-east-1")
	t.Setenv("TURF_WATCHER_OWN_PRINCIPALS", "arn:aws:iam::111122223333:role/turf")
	t.Setenv("TURF_WATCHER_POLL", "1m")
	o, err = parse([]string{"--ignore-events", "lambda.amazonaws.com:PublishVersion20150331", "--overlap", "6m", "--account", "111122223333"})
	if err != nil {
		t.Fatal(err)
	}
	c = o.accountConfig(aws.Config{})
	if len(*o.sources) != 2 || len(c.OwnPrincipals) != 1 || c.Tail.StaleAfter != 4*time.Minute || c.Tail.RereadInterval != 2*time.Minute ||
		!reflect.DeepEqual(c.Ignore, []string{"lambda.amazonaws.com:PublishVersion20150331"}) {
		t.Errorf("sources %v, config %+v", *o.sources, c)
	}
	// The override is taken without asking AWS, and the region to sign in says
	// which partition the account is in.
	for region, partition := range map[string]string{"": "aws", "eu-west-1": "aws", "us-gov-east-1": "aws-us-gov", "cn-northwest-1": "aws-cn"} {
		who, err := o.accountConfig(aws.Config{Region: region}).Identify(t.Context())
		if want := (input.Identity{Account: "111122223333", Partition: partition}); err != nil || who != want {
			t.Errorf("signing in to %q: identity %+v, %v", region, who, err)
		}
	}
}

func TestFlagsRefused(t *testing.T) {
	for _, tt := range []struct{ arg, want string }{
		{"--source=", "--source is required"},
		{"--source=Prod_East", "Prod_East"},
		{"--provider=provider[x].y", "no alias"},
		{"--own-principals=turf", "ARN"},
		{"--account=prod", "12 digits"},
		{"--poll=0s", "--poll"},
		{"--poll=1s", "at least 2s"},
		{"--lookback=25h", "at most 24h"},
		{"--ignore-events=CreateLogStream", "--ignore-events"},
		{"--ignore-events=logs:CreateLogStream", "--ignore-events"},
	} {
		args := []string{tt.arg}
		if !strings.HasPrefix(tt.arg, "--source=") {
			args = append(args, "--source=prod")
		}
		if _, err := parse(args); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: %v", tt.arg, err)
		}
	}
	if _, err := parse([]string{"--version"}); err != nil {
		t.Errorf("--version alone: %v", err)
	}
}

func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	return l.Addr().String()
}

// The whole program, with the real SDK and engine client over HTTP.
func TestRun(t *testing.T) {
	cloud := fakeaws.New()
	awsServer := httptest.NewServer(cloud.Handler())
	defer awsServer.Close()
	engine := signalstest.New("prod", false)
	engineServer := httptest.NewServer(engine)
	defer engineServer.Close()

	const provider = "hashicorp/aws"
	function := watcher.Object{ResourceType: "aws_lambda_function",
		IdentityJSON: `{"account_id":"111122223333","function_name":"hello","region":"us-west-2"}`}
	foreign := watcher.Object{ResourceType: "aws_lambda_function",
		IdentityJSON: `{"account_id":"444455556666","function_name":"hello","region":"us-west-2"}`}
	engine.SetWatchSet(provider, function, foreign)
	if _, err := cloud.Add(fakeaws.Record{
		"eventSource": "lambda.amazonaws.com", "eventName": "UpdateFunctionConfiguration20150331v2",
		"requestParameters": map[string]any{"functionName": "hello", "environment": "hunter2"},
		"userIdentity":      map[string]any{"type": "IAMUser", "arn": "arn:aws:iam::111122223333:user/ada"},
	}, 0); err != nil {
		t.Fatal(err)
	}

	t.Setenv("AWS_ACCESS_KEY_ID", "FAKE")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "fake")
	t.Setenv("AWS_CONFIG_FILE", "/nonexistent")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", "/nonexistent")
	t.Setenv("AWS_ENDPOINT_URL", awsServer.URL)
	probes, metrics := freeAddr(t), freeAddr(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- run(ctx, []string{"--engine-url", engineServer.URL, "--source", "prod", "--probe-address", probes,
			"--metrics-address", metrics, "--coalesce", "10ms", "--heartbeat", "100ms", "--log-level", "error"})
	}()
	await := func(what string, ok func() bool) {
		t.Helper()
		if !engine.Await(20*time.Second, ok) {
			cancel()
			t.Fatalf("no %s; the program: %v", what, <-done)
		}
	}
	await("signal", func() bool { return len(engine.Signals()) > 0 })
	await("resync", func() bool { return len(engine.Resyncs()) > 0 })
	await("heartbeat", func() bool { return engine.Heartbeats() > 0 })

	if s := engine.Signals()[0]; s.Object != function || !reflect.DeepEqual(s.Managers, []string{"arn:aws:iam::111122223333:user/ada"}) || s.ResourceVersion == "" {
		t.Errorf("signal %+v", s)
	}
	want := []watcher.ResyncItem{{Object: function, ResourceVersion: engine.Signals()[0].ResourceVersion},
		{Object: foreign, Uncovered: true, Reason: "another account"}}
	if got := engine.Resyncs()[0].Items; !reflect.DeepEqual(got, want) {
		t.Errorf("resync %+v", got)
	}
	get := func(url string) (int, string) {
		res, err := http.Get(url)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}
	if code, body := get("http://" + probes + "/readyz"); code != http.StatusOK {
		t.Errorf("/readyz: %d %s", code, body)
	}
	if _, body := get("http://" + metrics + "/metrics"); !strings.Contains(body, `turf_watcher_aws_events_total{outcome="delivered",region="us-west-2"} 1`) ||
		!strings.Contains(body, `turf_watcher_watch_set_items{provider="hashicorp/aws",source="prod"} 2`) {
		t.Errorf("/metrics:\n%s", body)
	}
	cancel()
	if err := <-done; err != nil {
		t.Errorf("run: %v", err)
	}
	sent, _ := json.Marshal(engine.Received())
	if bytes.Contains(sent, []byte("hunter2")) {
		t.Error("request content left the process")
	}
	if v := engine.Violations(); len(v) > 0 {
		t.Errorf("violations %v", v)
	}
}
