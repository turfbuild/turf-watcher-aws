package match_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/turfbuild/turf-watcher-aws/watcher/match"
)

func event(tb testing.TB, region, request, response string, arns ...string) match.Event {
	tb.Helper()
	v, err := match.NewValues(json.RawMessage(request), json.RawMessage(response), arns)
	if err != nil {
		tb.Fatal(err)
	}
	return match.Event{Account: "111122223333", Region: region, Values: v}
}

func TestMatch(t *testing.T) {
	const (
		function      = `{"account_id":"111122223333","region":"us-west-2","function_name":"hello"}`
		permission    = `{"account_id":"111122223333","region":"us-west-2","function_name":"hello","statement_id":"url","qualifier":null}`
		permissionOn  = `{"account_id":"111122223333","region":"us-west-2","function_name":"hello","statement_id":"url","qualifier":"live"}`
		role          = `{"account_id":"111122223333","name":"deployer"}`
		attachment    = `{"account_id":"111122223333","role":"deployer","policy_arn":"arn:aws:iam::aws:policy/ReadOnlyAccess"}`
		parameter     = `{"account_id":"111122223333","region":"us-west-2","name":"/app/db/host"}`
		flatParameter = `{"account_id":"111122223333","region":"us-west-2","name":"host"}`
		logGroup      = `{"account_id":"111122223333","region":"us-west-2","name":"/aws/lambda/hello"}`
		queue         = `{"url":"https://sqs.us-west-2.amazonaws.com/111122223333/jobs"}`
		topic         = `{"arn":"arn:aws:sns:us-west-2:111122223333:alerts"}`
		record        = `{"account_id":"111122223333","zone_id":"Z1EXAMPLE","name":"www.example.com","type":"A","set_identifier":""}`
		wildcard      = `{"account_id":"111122223333","zone_id":"Z1EXAMPLE","name":"*.example.com","type":"A","set_identifier":null}`
		service       = `{"account_id":"111122223333","region":"us-west-2","cluster":"main","name":"web"}`
		taskDef       = `{"account_id":"111122223333","region":"us-west-2","family":"web","revision":7}`
		aclRule       = `{"account_id":"111122223333","region":"us-west-2","network_acl_id":"acl-1","rule_number":100,"egress":false,"protocol":"6"}`
		group         = `{"account_id":"111122223333","region":"us-west-2","id":"sg-0aB"}`
		certificate   = `{"account_id":"111122223333","region":"us-west-2"}`
		bucketARN     = `{"arn":"arn:aws:s3:::assets","region":"us-west-2"}`
	)
	tests := []struct {
		name              string
		region            string // us-west-2 when empty
		request, response string
		arns              []string
		match, not        []string
	}{
		{
			name:    "a function by name",
			request: `{"functionName":"hello"}`,
			match:   []string{function}, not: []string{permission, logGroup},
		},
		{
			name:    "a function by ARN",
			request: `{"functionName":"arn:aws:lambda:us-west-2:111122223333:function:hello"}`,
			match:   []string{function},
		},
		{
			name:    "a function by an ARN with a version",
			request: `{"functionName":"arn:aws:lambda:us-west-2:111122223333:function:hello:3"}`,
			match:   []string{function},
		},
		{
			name:    "a function by a partial ARN",
			request: `{"functionName":"111122223333:function:hello"}`,
			match:   []string{function},
		},
		{
			name:    "a function by a partial ARN with an alias",
			request: `{"functionName":"111122223333:function:hello:live"}`,
			match:   []string{function},
		},
		{
			name:    "a function by name and version",
			request: `{"functionName":"hello:$LATEST"}`,
			match:   []string{function},
		},
		{
			name:    "a function whose name only starts the same",
			request: `{"functionName":"hello-2","description":"replaces hello"}`,
			arns:    []string{"arn:aws:lambda:us-west-2:111122223333:function:hello-2"},
			not:     []string{function, permission, logGroup},
		},
		{
			name:    "the same function name in another region",
			region:  "us-east-1",
			request: `{"functionName":"hello"}`,
			not:     []string{function},
		},
		{
			name:    "a permission, and its function",
			request: `{"functionName":"hello","statementId":"url","action":"lambda:InvokeFunctionUrl"}`,
			match:   []string{function, permission}, not: []string{permissionOn},
		},
		{
			name:    "a permission on an alias",
			request: `{"functionName":"hello","statementId":"url","qualifier":"live"}`,
			match:   []string{function, permission, permissionOn},
		},
		{
			name:    "a permission on an alias inside the function's name",
			request: `{"functionName":"hello:live","statementId":"url"}`,
			match:   []string{function, permission, permissionOn},
		},
		{
			name:    "a role, where IAM records",
			region:  "us-east-1",
			request: `{"roleName":"deployer"}`,
			match:   []string{role}, not: []string{attachment},
		},
		{
			name:    "a role that a regional call mentions",
			request: `{"role":"arn:aws:iam::111122223333:role/deployer"}`,
			not:     []string{role},
		},
		{
			name:    "a role's policy attachment, whose policy AWS owns",
			region:  "us-east-1",
			request: `{"roleName":"deployer","policyArn":"arn:aws:iam::aws:policy/ReadOnlyAccess"}`,
			match:   []string{role, attachment},
		},
		{
			name:    "a role with a path, by ARN",
			region:  "us-east-1",
			request: `{"resourceArn":"arn:aws:iam::111122223333:role/ci/deployer"}`,
			match:   []string{role},
		},
		{
			name:    "a parameter by name",
			request: `{"name":"/app/db/host"}`,
			match:   []string{parameter}, not: []string{flatParameter},
		},
		{
			name:  "a parameter by ARN",
			arns:  []string{"arn:aws:ssm:us-west-2:111122223333:parameter/app/db/host"},
			match: []string{parameter, flatParameter},
		},
		{
			name:  "a parameter without a path by ARN",
			arns:  []string{"arn:aws:ssm:us-west-2:111122223333:parameter/host"},
			match: []string{flatParameter}, not: []string{parameter},
		},
		{
			name:    "a log group by the ARN that covers its streams",
			request: `{"resourceArn":"arn:aws:logs:us-west-2:111122223333:log-group:/aws/lambda/hello:*"}`,
			match:   []string{logGroup},
		},
		{
			name:    "a log group's path is not a function",
			request: `{"logGroupName":"/aws/lambda/hello"}`,
			match:   []string{logGroup}, not: []string{function},
		},
		{
			name:    "a queue by URL, which holds its region and account",
			request: `{"queueUrl":"https://sqs.us-west-2.amazonaws.com/111122223333/jobs","attributes":{"DelaySeconds":"5"}}`,
			match:   []string{queue},
		},
		{
			name:    "a queue's name in another region",
			region:  "us-east-1",
			request: `{"queueUrl":"https://sqs.us-east-1.amazonaws.com/111122223333/jobs"}`,
			not:     []string{queue},
		},
		{
			name:    "a topic by ARN, which holds its region and account",
			request: `{"topicArn":"arn:aws:sns:us-west-2:111122223333:alerts"}`,
			match:   []string{topic},
		},
		{
			name:   "a record, with the zone and the name as Route 53 spells them",
			region: "us-east-1",
			request: `{"hostedZoneId":"/hostedzone/Z1EXAMPLE","changeBatch":{"changes":[
				{"action":"UPSERT","resourceRecordSet":{"name":"WWW.example.com.","type":"A"}}]}}`,
			match: []string{record}, not: []string{wildcard},
		},
		{
			name:   "a wildcard record, escaped",
			region: "us-east-1",
			request: `{"hostedZoneId":"Z1EXAMPLE","changeBatch":{"changes":[
				{"action":"UPSERT","resourceRecordSet":{"name":"\\052.example.com.","type":"A"}}]}}`,
			match: []string{wildcard}, not: []string{record},
		},
		{
			name:    "a record of another zone",
			region:  "us-east-1",
			request: `{"hostedZoneId":"Z2EXAMPLE","name":"www.example.com","type":"A"}`,
			not:     []string{record},
		},
		{
			name:    "a service by an ARN that also names its cluster",
			request: `{"resourceArn":"arn:aws:ecs:us-west-2:111122223333:service/main/web"}`,
			match:   []string{service},
		},
		{
			name:    "a number",
			request: `{"family":"web"}`, response: `{"taskDefinition":{"family":"web","revision":7.0}}`,
			match: []string{taskDef}, not: []string{service},
		},
		{
			name:    "a boolean",
			request: `{"networkAclId":"acl-1","ruleNumber":100,"egress":false,"aclProtocol":"6"}`,
			match:   []string{aclRule},
		},
		{
			name:    "the other direction's rule",
			request: `{"networkAclId":"acl-1","ruleNumber":100,"egress":true,"aclProtocol":"6"}`,
			not:     []string{aclRule},
		},
		{
			name:    "an ID in another case is another ID",
			request: `{"groupId":"sg-0ab"}`,
			not:     []string{group},
		},
		{
			name:    "an identity that names nothing never matches",
			request: `{"certificateIdentifier":"rds-ca","accountId":"111122223333","region":"us-west-2"}`,
			not:     []string{certificate},
		},
		{
			name:  "an ARN with no account",
			arns:  []string{"arn:aws:s3:::assets"},
			match: []string{bucketARN},
		},
		{
			name: "null bodies", request: `null`, response: `null`,
			not: []string{function, certificate},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			region := tt.region
			if region == "" {
				region = "us-west-2"
			}
			e := event(t, region, tt.request, tt.response, tt.arns...)
			items := slices.Concat(tt.match, tt.not)
			var got []string
			for _, i := range match.NewIndex(items, match.Scope{}).Match(e) {
				got = append(got, items[i])
			}
			if !slices.Equal(got, tt.match) {
				t.Errorf("matched\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(tt.match, "\n"))
			}
		})
	}
}

func TestRegion(t *testing.T) {
	tests := []struct{ identity, partition, want string }{
		{`{"account_id":"111122223333","region":"eu-west-1","id":"vpc-1"}`, "", "eu-west-1"},
		{`{"arn":"arn:aws:sns:ap-southeast-2:111122223333:alerts"}`, "", "ap-southeast-2"},
		{`{"arn":"arn:aws:sns:ap-southeast-2:111122223333:alerts","region":"us-west-2"}`, "", "us-west-2"},
		{`{"url":"https://sqs.eu-west-1.amazonaws.com/111122223333/jobs"}`, "", "eu-west-1"},
		{`{"url":"https://sqs.cn-northwest-1.amazonaws.com.cn/111122223333/jobs"}`, "", "cn-northwest-1"},
		{`{"url":"https://us-gov-west-1.queue.amazonaws.com/111122223333/jobs"}`, "", "us-gov-west-1"},
		{`{"url":"https://eu-west-1.example.com/111122223333/jobs"}`, "", "us-east-1"},
		{`{"account_id":"111122223333","name":"deployer"}`, "", "us-east-1"},
		{`{"account_id":"111122223333","name":"deployer"}`, match.PartitionGovCloud, "us-gov-west-1"},
		{`{"account_id":"111122223333","name":"deployer"}`, match.PartitionChina, "cn-north-1"},
		{`{"arn":"arn:aws-us-gov:iam::111122223333:policy/p"}`, "", "us-gov-west-1"},
		{`{"arn":"arn:aws-cn:iam::111122223333:policy/p"}`, match.PartitionAWS, "cn-north-1"},
		{`{"account_id":"111122223333","region":null,"name":"deployer"}`, "", "us-east-1"},
	}
	for _, tt := range tests {
		got, err := match.Region(tt.identity, tt.partition)
		if err != nil || got != tt.want {
			t.Errorf("Region(%s, %q) = %q, %v, want %q", tt.identity, tt.partition, got, err, tt.want)
		}
	}
	for _, bad := range []string{"", "null", "[]", `"x"`} {
		if got, err := match.Region(bad, ""); err == nil {
			t.Errorf("Region(%q) = %q, want an error", bad, got)
		}
	}
}

// The region of one item can tell the partition of those that name none.
func TestPartitionOfTheWatchSet(t *testing.T) {
	ix := match.NewIndex([]string{
		`{"account_id":"111122223333","name":"deployer"}`,
		`{"account_id":"111122223333","region":"us-gov-east-1","id":"vpc-1"}`,
	}, match.Scope{})
	if got := ix.Regions(); !slices.Equal(got, []string{"us-gov-east-1", "us-gov-west-1"}) {
		t.Errorf("regions %v", got)
	}
}

func TestAccountOfAnIdentityWithoutOne(t *testing.T) {
	ix := match.NewIndex([]string{
		`{"arn":"arn:aws:sns:us-west-2:111122223333:alerts"}`,
		`{"arn":"arn:aws:sns:us-west-2:444455556666:alerts"}`,
		`{"queue_url":"https://sqs.us-west-2.amazonaws.com/444455556666/jobs"}`,
		`{"target":"arn:aws:sns:us-west-2:111122223333:alerts","via":"arn:aws:sns:us-west-2:444455556666:alerts"}`,
	}, match.Scope{})
	e := event(t, "us-west-2", `{"a":"arn:aws:sns:us-west-2:111122223333:alerts","b":"arn:aws:sns:us-west-2:444455556666:alerts",
		"c":"https://sqs.us-west-2.amazonaws.com/444455556666/jobs"}`, "")
	// The last names two accounts, so either may be its own.
	if got := ix.Match(e); !slices.Equal(got, []int{0, 3}) {
		t.Errorf("matched %v", got)
	}
}

func TestUnmatchable(t *testing.T) {
	ix := match.NewIndex([]string{
		`{"account_id":"111122223333","region":"eu-west-1"}`,
		`not json`,
		`{"account_id":"111122223333","region":"us-west-2","id":"vpc-1"}`,
		`{"account_id":"111122223333","region":"eu-west-1","name":"","path":null}`,
	}, match.Scope{})
	for i, want := range []string{match.ReasonNoValues, match.ReasonNotObject, "", match.ReasonNoValues} {
		if got := ix.Unmatchable(i); got != want {
			t.Errorf("item %d: %q, want %q", i, got, want)
		}
	}
	// No event can match in eu-west-1, so it is not worth tailing.
	if got := ix.Regions(); !slices.Equal(got, []string{"us-west-2"}) {
		t.Errorf("regions %v", got)
	}
	if got := ix.Region(0); got != "eu-west-1" {
		t.Errorf("region of item 0: %q", got)
	}
}

func TestScope(t *testing.T) {
	ix := match.NewIndex([]string{
		`{"account_id":"444455556666","region":"eu-west-1","id":"vpc-1"}`,
		`{"arn":"arn:aws:sns:eu-west-1:444455556666:alerts"}`,
		`{"account_id":"111122223333","name":"deployer"}`,
		`{"arn":"arn:aws:s3:::assets"}`,
	}, match.Scope{Account: "111122223333", Partition: match.PartitionGovCloud})
	for i, want := range []string{match.ReasonOtherAccount, match.ReasonOtherAccount, "", ""} {
		if got := ix.Unmatchable(i); got != want {
			t.Errorf("item %d: %q, want %q", i, got, want)
		}
	}
	if got := ix.Regions(); !slices.Equal(got, []string{"us-east-1", "us-gov-west-1"}) {
		t.Errorf("regions %v", got)
	}
}

func TestValuesPrintNoContent(t *testing.T) {
	e := event(t, "us-west-2", `{"password":"hunter2"}`, "")
	for _, s := range []string{fmt.Sprint(e), fmt.Sprintf("%+v", e), fmt.Sprintf("%#v", e)} {
		if strings.Contains(s, "hunter2") {
			t.Errorf("printed %s", s)
		}
	}
	_, err := match.NewValues(json.RawMessage(`{"password":"hunter2`), nil, nil)
	if err == nil || strings.Contains(err.Error(), "hunter2") {
		t.Errorf("error %v", err)
	}
}

// An event of CloudTrail's largest size, made of nothing but separators.
func TestLargeEventIsBounded(t *testing.T) {
	long := `"` + strings.Repeat("/:", 1000) + `"`
	parts := make([]string, 0, 128)
	for i := range 128 {
		parts = append(parts, fmt.Sprintf(`"arn:aws:x:::%d%s`, i, long[1:]))
	}
	start := time.Now()
	e := event(t, "us-west-2", `[`+strings.Join(parts, ",")+`,"last"]`, "")
	if n := e.Values.Len(); n > 128*4*64 {
		t.Errorf("%d values", n)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("took %v", d)
	}
	if got := match.NewIndex([]string{`{"region":"us-west-2","id":"last"}`}, match.Scope{}).Match(e); len(got) != 1 {
		t.Error("the last value of a large event was not found")
	}
}

// watchSet is n items of the kinds and proportions of a large fleet, in five
// regions.
func watchSet(n int) []string {
	regions := []string{"us-east-1", "us-east-2", "us-west-2", "eu-west-1", "eu-central-1"}
	out := make([]string, 0, n)
	for i := 0; len(out) < n; i++ {
		at := fmt.Sprintf(`"account_id":"111122223333","region":"%s"`, regions[i%len(regions)])
		out = append(out,
			fmt.Sprintf(`{%s,"function_name":"fn-%d"}`, at, i),
			// Every one of these shares its statement, as a module's would.
			fmt.Sprintf(`{%s,"function_name":"fn-%d","statement_id":"AllowPublicFunctionUrl","qualifier":null}`, at, i),
			fmt.Sprintf(`{%s,"name":"/aws/lambda/fn-%d"}`, at, i),
			fmt.Sprintf(`{"account_id":"111122223333","role":"role-%d","policy_arn":"arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"}`, i),
			fmt.Sprintf(`{"account_id":"111122223333","zone_id":"Z1EXAMPLE","name":"h%d.example.com","type":"A","set_identifier":null}`, i),
		)
	}
	return out[:n]
}

func BenchmarkNewIndex50k(b *testing.B) {
	items := watchSet(50_000)
	b.ReportAllocs()
	for b.Loop() {
		match.NewIndex(items, match.Scope{})
	}
}

// The fixtures' events in turn, their values already taken, against 50,000
// items.
func BenchmarkMatch50k(b *testing.B) {
	ix := match.NewIndex(watchSet(50_000), match.Scope{})
	f := loadFixtures(b)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		ix.Match(f.events[i%len(f.events)].Event)
		i++
	}
}

// One event that matches a function and its permission, from its JSON on.
func BenchmarkValuesAndMatch50k(b *testing.B) {
	ix := match.NewIndex(watchSet(50_000), match.Scope{})
	request := json.RawMessage(`{"functionName":"fn-4242","statementId":"AllowPublicFunctionUrl"}`)
	b.ReportAllocs()
	for b.Loop() {
		v, err := match.NewValues(request, nil, []string{"arn:aws:lambda:us-west-2:111122223333:function:fn-4242"})
		if err != nil {
			b.Fatal(err)
		}
		if n := len(ix.Match(match.Event{Account: "111122223333", Region: "us-west-2", Values: v})); n != 2 {
			b.Fatalf("%d matches", n)
		}
	}
}

// The largest real event of the fixtures, which launched an instance.
func BenchmarkValuesRunInstances(b *testing.B) {
	var records []struct {
		EventName                           string
		RequestParameters, ResponseElements json.RawMessage
	}
	readJSON(b, "../testdata/events.json", &records)
	i := slices.IndexFunc(records, func(r struct {
		EventName                           string
		RequestParameters, ResponseElements json.RawMessage
	}) bool {
		return r.EventName == "RunInstances"
	})
	b.ReportAllocs()
	for b.Loop() {
		if _, err := match.NewValues(records[i].RequestParameters, records[i].ResponseElements, nil); err != nil {
			b.Fatal(err)
		}
	}
}
