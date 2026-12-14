package match_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/turfbuild/turf-watcher-aws/watcher/match"
	"github.com/turfbuild/turf-watcher-aws/watcher/service"
	"github.com/turfbuild/turf-watcher-aws/watcher/trail"
)

const (
	account = "111122223333"
	west    = "us-west-2"
	east    = "us-east-1"
)

func item(identity string, types ...string) match.Item {
	return match.Item{Identity: identity, Types: types}
}

// wrote is a call, as the tail hands it over.
func wrote(t testing.TB, source, name, region, request string) trail.Event {
	t.Helper()
	e, err := trail.Decode(fmt.Sprintf(`{"eventID":"e","eventTime":"2026-11-20T07:07:17Z","eventSource":"%s.amazonaws.com",
		"eventName":%q,"awsRegion":%q,"recipientAccountId":%q,"requestParameters":%s}`, source, name, region, account, request))
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func matches(ix *match.Index, e trail.Event) []int {
	objects, _ := service.Default.Resolve(e)
	return ix.Match(e.Account, e.Region, objects)
}

func TestMatch(t *testing.T) {
	const (
		hello      = `{"account_id":"111122223333","function_name":"hello","region":"us-west-2"}`
		permission = `{"account_id":"111122223333","function_name":"hello","qualifier":null,"region":"us-west-2","statement_id":"s3"}`
		onAlias    = `{"account_id":"111122223333","function_name":"hello","qualifier":"live","region":"us-west-2","statement_id":"s3"}`
		other      = `{"account_id":"111122223333","function_name":"hello","qualifier":"","region":"us-west-2","statement_id":"sns"}`
	)
	items := []match.Item{
		0:  item(hello, "aws_lambda_function"),
		1:  item(permission, "aws_lambda_permission"),
		2:  item(onAlias, "aws_lambda_permission"),
		3:  item(other, "aws_lambda_permission"),
		4:  item(`{"account_id":"111122223333","function_name":"hello","region":"eu-west-1"}`, "aws_lambda_function"),
		5:  item(`{"account_id":"444455556666","function_name":"hello","region":"us-west-2"}`, "aws_lambda_function"),
		6:  item(`{"account_id":"111122223333","name":"hello","region":"us-west-2"}`, "aws_ssm_parameter"),
		7:  item(`{"account_id":"111122223333","name":"hello"}`, "aws_iam_role"),
		8:  item(`{"account_id":"111122223333","bucket":"b","region":"us-west-2"}`, "aws_s3_bucket", "aws_s3_bucket_versioning"),
		9:  item(`{"account_id":"111122223333","bucket":"c","region":"us-west-2"}`, "aws_s3_bucket_policy"),
		10: item(`{"arn":"arn:aws:iam::111122223333:role/aws-service-role/ecs.amazonaws.com/AWSServiceRoleForECS"}`, "aws_iam_service_linked_role"),
		11: item(`{"log_group_arn":"arn:aws:logs:us-west-2:111122223333:log-group:g"}`, "aws_cloudwatch_log_transformer"),
		12: item(`{"account_id":"111122223333"}`, "aws_iam_outbound_web_identity_federation"),
		13: item(`{"account_id":"111122223333","layer_name":"deps","region":"us-west-2","version":4}`, "aws_lambda_layer_version"),
		14: item(`{"account_id":"111122223333","function_name":"arn:aws:lambda:us-west-2:111122223333:function:hello","name":"live","region":"us-west-2"}`, "aws_lambda_alias"),
		15: item(`{"account_id":"111122223333","function_name":"hello","region":"us-west-2"}`, "aws_lambda_function"),
	}
	ix := match.NewIndex(service.Default, items, match.Scope{})
	for _, tt := range []struct {
		name, source, call, region, request string
		want                                []int
	}{
		{"by name", "lambda", "UpdateFunctionCode20150331v2", west, `{"functionName":"hello"}`, []int{0, 15}},
		{"another region", "lambda", "UpdateFunctionCode20150331v2", "eu-west-1", `{"functionName":"hello"}`, []int{4}},
		{"a region with nothing", "lambda", "UpdateFunctionCode20150331v2", east, `{"functionName":"hello"}`, nil},
		{"another name", "lambda", "UpdateFunctionCode20150331v2", west, `{"functionName":"hello2","description":"hello"}`, nil},
		{"another type with the name", "ssm", "PutParameter", west, `{"name":"hello"}`, []int{6}},
		{"a global service", "iam", "TagRole", east, `{"roleName":"hello"}`, []int{7}},
		{"a permission, and not its function", "lambda", "AddPermission20150331v2", west, `{"functionName":"hello","statementId":"s3"}`, []int{1}},
		{"a permission on an alias", "lambda", "RemovePermission20150331v2", west, `{"functionName":"hello:live","statementId":"s3"}`, []int{2}},
		{"what goes with a function", "lambda", "DeleteFunction20150331", west, `{"functionName":"hello"}`, []int{0, 1, 2, 3, 14, 15}},
		{"what goes with a version", "lambda", "DeleteFunction20150331", west, `{"functionName":"hello","qualifier":"live"}`, []int{0, 2, 15}},
		{"types that share an identity", "s3", "PutBucketVersioning", west, `{"bucketName":"b"}`, []int{8}},
		{"a type that the call does not write", "s3", "PutBucketVersioning", west, `{"bucketName":"c"}`, nil},
		{"an identity that is an ARN", "iam", "DeleteServiceLinkedRole", east, `{"roleName":"AWSServiceRoleForECS"}`, []int{10}},
		{"an ARN that the call does not have", "logs", "PutTransformer", west, `{"logGroupIdentifier":"g"}`, []int{11}},
		{"one in each account", "iam", "EnableOutboundWebIdentityFederation", east, `null`, []int{12}},
		{"a number", "lambda", "DeleteLayerVersion20181031", west, `{"layerName":"deps","versionNumber":4}`, []int{13}},
		{"a function given by ARN in the configuration", "lambda", "UpdateAlias20150331", west, `{"functionName":"hello","name":"live"}`, []int{14}},
	} {
		if got := matches(ix, wrote(t, tt.source, tt.call, tt.region, tt.request)); !slices.Equal(got, tt.want) {
			t.Errorf("%s: matched %v, want %v", tt.name, got, tt.want)
		}
	}
	if got := ix.Regions(); !slices.Equal(got, []string{"eu-west-1", east, west}) {
		t.Errorf("regions %v", got)
	}
}

func TestUncovered(t *testing.T) {
	items := []match.Item{
		item(`{"account_id":"111122223333","region":"us-west-2","id":"vpc-1"}`, "aws_vpc"),
		item(`{"account_id":"444455556666","region":"ap-south-1","function_name":"hello"}`, "aws_lambda_function"),
		item(`{"arn":"arn:aws:iam::444455556666:policy/p"}`, "aws_iam_policy"),
		item(`[]`, "aws_iam_policy"),
		item(`{"account_id":"111122223333","function_name":"hello"}`, "aws_lambda_function"),
		item(`{"account_id":"111122223333","region":"us-west-2","function_name":"hello"}`),
		item(`{"account_id":"111122223333","region":"us-west-2","bucket":"b","key":"k"}`, "aws_s3_object"),
		// Watched for the one type all the same.
		item(`{"account_id":"111122223333","region":"us-west-2","bucket":"b"}`, "aws_s3_bucket", "aws_s3_bucket_new"),
		item(`{"account_id":"111122223333","name":"deployer"}`, "aws_iam_role"),
	}
	ix := match.NewIndex(service.Default, items, match.Scope{Account: account, Partition: "aws-us-gov"})
	for i, want := range []string{
		"no rule for aws_vpc", match.ReasonOtherAccount, match.ReasonOtherAccount, match.ReasonNotObject, match.ReasonNoRegion, match.ReasonNoTypes,
		"no rule for aws_s3_object: CloudTrail's event history has no calls on objects", "no rule for aws_s3_bucket_new", "",
	} {
		if got := ix.Uncovered(i); got != want {
			t.Errorf("item %d: %q, want %q", i, got, want)
		}
	}
	if got := matches(ix, wrote(t, "s3", "PutBucketTagging", west, `{"bucketName":"b"}`)); !slices.Equal(got, []int{7}) {
		t.Errorf("matched %v", got)
	}
	// Regions where nothing can match are not worth reading.
	if got := ix.Regions(); !slices.Equal(got, []string{"us-gov-west-1", west}) {
		t.Errorf("regions %v", got)
	}
}

// One identity that names a region tells the partition of those that do not.
func TestPartition(t *testing.T) {
	role := item(`{"account_id":"111122223333","name":"deployer"}`, "aws_iam_role")
	for identity, want := range map[string]string{
		`{"region":"us-gov-east-1","id":"x"}`:                        "us-gov-west-1",
		`{"region":"cn-northwest-1","id":"x"}`:                       "cn-north-1",
		`{"region":"eu-west-1","id":"x"}`:                            "us-east-1",
		`{"arn":"arn:aws-us-gov:iam::111122223333:policy/p"}`:        "us-gov-west-1",
		`{"account_id":"111122223333","name":"another","path":null}`: "us-east-1",
	} {
		ix := match.NewIndex(service.Default, []match.Item{role, item(identity, "aws_vpc")}, match.Scope{})
		if got := ix.Region(0); got != want {
			t.Errorf("with %s: %s, want %s", identity, got, want)
		}
	}
}

func TestTyped(t *testing.T) {
	old := item(`{"account_id":"111122223333","name":"deployer"}`)
	if match.NewIndex(service.Default, []match.Item{old}, match.Scope{}).Typed() {
		t.Error("an item without types counts")
	}
	if !match.NewIndex(service.Default, []match.Item{old, item(`{}`, "aws_vpc")}, match.Scope{}).Typed() {
		t.Error("one item with types does not count")
	}
}

// watchSet is n items of a large fleet, in five regions.
func watchSet(n int) []match.Item {
	regions := []string{east, "us-east-2", west, "eu-west-1", "eu-central-1"}
	out := make([]match.Item, 0, n)
	for i := 0; len(out) < n; i++ {
		at := fmt.Sprintf(`"account_id":"111122223333","region":"%s"`, regions[i%len(regions)])
		out = append(out,
			item(fmt.Sprintf(`{%s,"function_name":"fn-%d"}`, at, i), "aws_lambda_function"),
			// Every one of these has the same statement, as a module's would.
			item(fmt.Sprintf(`{%s,"function_name":"fn-%d","statement_id":"AllowPublicFunctionUrl","qualifier":null}`, at, i), "aws_lambda_permission"),
			item(fmt.Sprintf(`{%s,"name":"/aws/lambda/fn-%d"}`, at, i), "aws_cloudwatch_log_group"),
			item(fmt.Sprintf(`{"account_id":"111122223333","role":"role-%d","policy_arn":"arn:aws:iam::aws:policy/ReadOnlyAccess"}`, i), "aws_iam_role_policy_attachment"),
			item(fmt.Sprintf(`{"account_id":"111122223333","name":"role-%d"}`, i), "aws_iam_role"),
		)
	}
	return out[:n]
}

func BenchmarkNewIndex50k(b *testing.B) {
	items := watchSet(50_000)
	b.ReportAllocs()
	for b.Loop() {
		match.NewIndex(service.Default, items, match.Scope{})
	}
}

// From a decoded event to the items, in 50,000.
func BenchmarkMatch50k(b *testing.B) {
	ix := match.NewIndex(service.Default, watchSet(50_000), match.Scope{})
	for name, e := range map[string]trail.Event{
		"exact":     wrote(b, "lambda", "RemovePermission20150331v2", west, `{"functionName":"fn-4242","statementId":"AllowPublicFunctionUrl"}`),
		"goes with": wrote(b, "lambda", "DeleteFunction20150331", west, `{"functionName":"fn-4242"}`),
		"unmatched": wrote(b, "lambda", "UpdateFunctionCode20150331v2", west, `{"functionName":"elsewhere"}`),
	} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				matches(ix, e)
			}
		})
	}
}
