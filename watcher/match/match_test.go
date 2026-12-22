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

func item(identity, typ string) match.Item {
	return match.Item{Type: typ, Identity: identity}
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
		8:  item(`{"account_id":"111122223333","bucket":"b","region":"us-west-2"}`, "aws_s3_bucket"),
		9:  item(`{"account_id":"111122223333","bucket":"c","region":"us-west-2"}`, "aws_s3_bucket_policy"),
		10: item(`{"arn":"arn:aws:iam::111122223333:role/aws-service-role/ecs.amazonaws.com/AWSServiceRoleForECS"}`, "aws_iam_service_linked_role"),
		11: item(`{"log_group_arn":"arn:aws:logs:us-west-2:111122223333:log-group:g"}`, "aws_cloudwatch_log_transformer"),
		12: item(`{"account_id":"111122223333"}`, "aws_iam_outbound_web_identity_federation"),
		13: item(`{"account_id":"111122223333","layer_name":"deps","region":"us-west-2","version":4}`, "aws_lambda_layer_version"),
		14: item(`{"account_id":"111122223333","function_name":"arn:aws:lambda:us-west-2:111122223333:function:hello","name":"live","region":"us-west-2"}`, "aws_lambda_alias"),
		// Other types that share an identity with the ones above.
		15: item(`{"account_id":"111122223333","bucket":"b","region":"us-west-2"}`, "aws_s3_bucket_versioning"),
		16: item(`{"account_id":"111122223333","bucket":"b","region":"us-west-2"}`, "aws_s3_bucket_policy"),
		17: item(`{"account_id":"111122223333","name":"hello","region":"us-west-2"}`, "aws_ecs_cluster"),
		18: item(`{"account_id":"111122223333","cluster_identifier":"aurora","region":"us-east-1"}`, "aws_rds_cluster"),
	}
	ix := match.NewIndex(service.Default, items, match.Scope{})
	for _, tt := range []struct {
		name, source, call, region, request string
		want                                []int
	}{
		{"by name", "lambda", "UpdateFunctionCode20150331v2", west, `{"functionName":"hello"}`, []int{0}},
		{"another region", "lambda", "UpdateFunctionCode20150331v2", "eu-west-1", `{"functionName":"hello"}`, []int{4}},
		{"a region with nothing", "lambda", "UpdateFunctionCode20150331v2", east, `{"functionName":"hello"}`, nil},
		{"another name", "lambda", "UpdateFunctionCode20150331v2", west, `{"functionName":"hello2","description":"hello"}`, nil},
		{"another type with the name", "ssm", "PutParameter", west, `{"name":"hello"}`, []int{6}},
		{"a global service", "iam", "TagRole", east, `{"roleName":"hello"}`, []int{7}},
		{"a permission, and not its function", "lambda", "AddPermission20150331v2", west, `{"functionName":"hello","statementId":"s3"}`, []int{1}},
		{"a permission on an alias", "lambda", "RemovePermission20150331v2", west, `{"functionName":"hello:live","statementId":"s3"}`, []int{2}},
		{"what goes with a function", "lambda", "DeleteFunction20150331", west, `{"functionName":"hello"}`, []int{0, 1, 2, 3, 14}},
		{"what goes with a version", "lambda", "DeleteFunction20150331", west, `{"functionName":"hello","qualifier":"live"}`, []int{0, 2}},
		{"one of the types that share an identity", "s3", "PutBucketTagging", west, `{"bucketName":"b"}`, []int{8}},
		{"two of them: the provider reads versioning into the bucket too", "s3", "PutBucketVersioning", west, `{"bucketName":"b"}`, []int{8, 15}},
		{"all of them", "s3", "DeleteBucket", west, `{"bucketName":"b"}`, []int{8, 15, 16}},
		{"a type that the call does not write", "s3", "PutBucketVersioning", west, `{"bucketName":"c"}`, nil},
		{"an identity that is an ARN", "iam", "DeleteServiceLinkedRole", east, `{"roleName":"AWSServiceRoleForECS"}`, []int{10}},
		{"an ARN that the call does not have", "logs", "PutTransformer", west, `{"logGroupIdentifier":"g"}`, []int{11}},
		{"one in each account", "iam", "EnableOutboundWebIdentityFederation", east, `null`, []int{12}},
		{"a number", "lambda", "DeleteLayerVersion20181031", west, `{"layerName":"deps","versionNumber":4}`, []int{13}},
		{"an object in a region the call names", "rds", "CreateGlobalCluster", west,
			`{"globalClusterIdentifier":"g","sourceDBClusterIdentifier":"arn:aws:rds:us-east-1:111122223333:cluster:aurora"}`, []int{18}},
		{"not the one with its name in the call's region", "rds", "CreateGlobalCluster", west,
			`{"globalClusterIdentifier":"g","sourceDBClusterIdentifier":"arn:aws:rds:us-west-2:111122223333:cluster:aurora"}`, nil},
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

// Identities as the engine keeps them, with nulls, numbers and booleans, against
// calls on their objects and on their neighbours.
func TestMatchEC2(t *testing.T) {
	const at = `{"account_id":"111122223333","region":"us-west-2",`
	ix := match.NewIndex(service.Default, []match.Item{
		0:  item(at+`"id":"i-1"}`, "aws_instance"),
		1:  item(at+`"id":"vpc-1"}`, "aws_vpc"),
		2:  item(at+`"id":"rtb-1"}`, "aws_route_table"),
		3:  item(at+`"route_table_id":"rtb-1","destination_cidr_block":"0.0.0.0/0","destination_ipv6_cidr_block":null,"destination_prefix_list_id":null}`, "aws_route"),
		4:  item(at+`"route_table_id":"rtb-1","destination_cidr_block":"","destination_ipv6_cidr_block":"::/0","destination_prefix_list_id":""}`, "aws_route"),
		5:  item(at+`"network_acl_id":"acl-1","rule_number":100,"egress":false,"protocol":"tcp"}`, "aws_network_acl_rule"),
		6:  item(at+`"network_acl_id":"acl-1","rule_number":100,"egress":true,"protocol":"6"}`, "aws_network_acl_rule"),
		7:  item(at+`"image_id":"ami-1","group":"all","launch_permission_account_id":null,"organization_arn":null,"organizational_unit_arn":null}`, "aws_ami_launch_permission"),
		8:  item(at+`"image_id":"ami-1","group":null,"launch_permission_account_id":"444455556666","organization_arn":null,"organizational_unit_arn":null}`, "aws_ami_launch_permission"),
		9:  item(`{"account_id":"111122223333","region":"us-west-2"}`, "aws_ebs_encryption_by_default"),
		10: item(`{"account_id":"111122223333","region":"us-west-2"}`, "aws_ec2_serial_console_access"),
		11: item(at+`"vpc_endpoint_id":"vpce-1","route_table_id":"rtb-1"}`, "aws_vpc_endpoint_route_table_association"),
		12: item(at+`"device_name":"/dev/sdf","instance_id":"i-1","volume_id":"vol-1"}`, "aws_volume_attachment"),
	}, match.Scope{})
	for _, tt := range []struct {
		call, request string
		want          []int
	}{
		{"CreateTags", `{"resourcesSet":{"items":[{"resourceId":"i-1"},{"resourceId":"rtb-1"},{"resourceId":"i-9"}]}}`, []int{0, 2}},
		{"DeleteRoute", `{"routeTableId":"rtb-1","destinationCidrBlock":"0.0.0.0/0"}`, []int{2, 3}},
		{"DeleteRoute", `{"routeTableId":"rtb-1","destinationIpv6CidrBlock":"::/0"}`, []int{2, 4}},
		{"DeleteRoute", `{"routeTableId":"rtb-1","destinationCidrBlock":"10.0.0.0/8"}`, []int{2}},
		{"DeleteRouteTable", `{"routeTableId":"rtb-1"}`, []int{2, 3, 4, 11}},
		{"ReplaceNetworkAclEntry", `{"networkAclId":"acl-1","ruleNumber":100,"egress":false,"aclProtocol":"6"}`, []int{5}},
		{"DeleteNetworkAclEntry", `{"networkAclId":"acl-1","ruleNumber":100,"egress":true}`, []int{6}},
		{"DeleteNetworkAclEntry", `{"networkAclId":"acl-1","ruleNumber":101,"egress":true}`, nil},
		{"DeleteNetworkAcl", `{"networkAclId":"acl-1"}`, []int{5, 6}},
		{"ModifyImageAttribute", `{"imageId":"ami-1","launchPermission":{"remove":{"items":[{"userId":"444455556666"}]}}}`, []int{8}},
		{"ResetImageAttribute", `{"imageId":"ami-1"}`, []int{7, 8}},
		{"DisableEbsEncryptionByDefault", `{"DisableEbsEncryptionByDefaultRequest":""}`, []int{9}},
		{"TerminateInstances", `{"instancesSet":{"items":[{"instanceId":"i-1"}]}}`, []int{0, 12}},
		{"DeleteVpcEndpoints", `{"DeleteVpcEndpointsRequest":{"VpcEndpointId":{"tag":1,"content":"vpce-1"}}}`, []int{11}},
	} {
		if got := matches(ix, wrote(t, "ec2", tt.call, west, tt.request)); !slices.Equal(got, tt.want) {
			t.Errorf("%s %s: matched %v, want %v", tt.call, tt.request, got, tt.want)
		}
	}
}

func TestUncovered(t *testing.T) {
	items := []match.Item{
		item(`{"account_id":"111122223333","region":"us-west-2","id":"vpc-1"}`, "aws_example"),
		item(`{"account_id":"444455556666","region":"ap-south-1","function_name":"hello"}`, "aws_lambda_function"),
		item(`{"arn":"arn:aws:iam::444455556666:policy/p"}`, "aws_iam_policy"),
		item(`[]`, "aws_iam_policy"),
		item(`{"account_id":"111122223333","function_name":"hello"}`, "aws_lambda_function"),
		item(`{"account_id":"111122223333","region":"us-west-2","bucket":"b","key":"k"}`, "aws_s3_object"),
		// The one type has a rule and the other has none.
		item(`{"account_id":"111122223333","region":"us-west-2","bucket":"b"}`, "aws_s3_bucket"),
		item(`{"account_id":"111122223333","region":"us-west-2","bucket":"b"}`, "aws_s3_bucket_new"),
		item(`{"account_id":"111122223333","name":"deployer"}`, "aws_iam_role"),
	}
	ix := match.NewIndex(service.Default, items, match.Scope{Account: account, Partition: "aws-us-gov"})
	for i, want := range []string{
		"no rule for aws_example", match.ReasonOtherAccount, match.ReasonOtherAccount, match.ReasonNotObject, match.ReasonNoRegion,
		"no rule for aws_s3_object: CloudTrail's event history has no calls on objects", "", "no rule for aws_s3_bucket_new", "",
	} {
		if got := ix.Uncovered(i); got != want {
			t.Errorf("item %d: %q, want %q", i, got, want)
		}
	}
	if got := matches(ix, wrote(t, "s3", "PutBucketTagging", west, `{"bucketName":"b"}`)); !slices.Equal(got, []int{6}) {
		t.Errorf("matched %v", got)
	}
	for i, want := range []string{"", "", "", "", "", "", west, "", "us-gov-west-1"} {
		if got := ix.Region(i); got != want {
			t.Errorf("item %d: in %q, want %q", i, got, want)
		}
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
		ix := match.NewIndex(service.Default, []match.Item{role, item(identity, "aws_example")}, match.Scope{})
		if got := ix.Region(0); got != want {
			t.Errorf("with %s: %s, want %s", identity, got, want)
		}
	}
}

// A watch set of global objects alone names no region, and the scope says
// where their calls are recorded.
func TestPartitionOfTheScope(t *testing.T) {
	role := item(`{"account_id":"111122223333","name":"deployer"}`, "aws_iam_role")
	for region, want := range map[string]string{
		"":               "us-east-1",
		"ap-southeast-2": "us-east-1",
		"us-gov-east-1":  "us-gov-west-1",
		"cn-northwest-1": "cn-north-1",
		// One region of each of the other partitions.
		"us-iso-west-1":   "us-iso-east-1",
		"us-isob-west-1":  "us-isob-east-1",
		"eu-isoe-west-1":  "eu-isoe-west-1",
		"us-isof-east-1":  "us-isof-south-1",
		"eusc-de-east-1":  "eusc-de-east-1",
		"eu-central-1":    "us-east-1",
		"us-west-2":       "us-east-1",
		"mx-central-1":    "us-east-1",
		"not-a-region-99": "us-east-1",
	} {
		ix := match.NewIndex(service.Default, []match.Item{role}, match.Scope{Partition: match.PartitionOf(region)})
		if got := ix.Regions(); !slices.Equal(got, []string{want}) {
			t.Errorf("signed in to %q: regions %v, want %s", region, got, want)
		}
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

// An SQS queue's identity is its URL, which names its region and account.
func TestQueueURL(t *testing.T) {
	items := []match.Item{
		item(`{"url":"https://sqs.us-west-2.amazonaws.com/111122223333/jobs"}`, "aws_sqs_queue"),
		item(`{"queue_url":"https://eu-west-1.queue.amazonaws.com/111122223333/jobs"}`, "aws_sqs_queue_policy"),
		item(`{"url":"https://sqs.us-west-2.amazonaws.com/444455556666/jobs"}`, "aws_sqs_queue"),
		item(`{"url":"jobs"}`, "aws_sqs_queue"),
	}
	ix := match.NewIndex(service.Default, items, match.Scope{Account: account})
	for i, want := range []string{"", "", match.ReasonOtherAccount, match.ReasonNoRegion} {
		if got := ix.Uncovered(i); got != want {
			t.Errorf("item %d: %q, want %q", i, got, want)
		}
	}
	if got := ix.Regions(); !slices.Equal(got, []string{"eu-west-1", west}) {
		t.Errorf("regions %v", got)
	}
	e := wrote(t, "sqs", "SetQueueAttributes", "eu-west-1", `{"queueUrl":"https://sqs.eu-west-1.amazonaws.com/111122223333/jobs"}`)
	if got := matches(ix, e); !slices.Equal(got, []int{1}) {
		t.Errorf("matched %v", got)
	}
	e = wrote(t, "sqs", "TagQueue", west, `{"queueUrl":"https://us-west-2.queue.amazonaws.com/111122223333/jobs"}`)
	if got := matches(ix, e); !slices.Equal(got, []int{0}) {
		t.Errorf("matched %v", got)
	}
}

// A queue's URL has the spellings of SQS's endpoints: FIPS, dual-stack, a VPC
// endpoint's, other partitions', with a slash at its end. Any of them in an
// identity is the queue in the region of its host, and any of them in a call
// is the queue of that account and name in the call's region.
func TestQueueURLSpellings(t *testing.T) {
	const iso = "us-iso-east-1"
	items := []match.Item{
		item(`{"url":"https://sqs-fips.us-east-1.amazonaws.com/111122223333/jobs"}`, "aws_sqs_queue"),
		item(`{"url":"https://sqs.eu-west-1.api.aws/111122223333/jobs"}`, "aws_sqs_queue"),
		item(`{"url":"https://sqs.`+iso+`.c2s.ic.gov/111122223333/jobs"}`, "aws_sqs_queue"),
		item(`{"url":"https://sqs.us-west-2.amazonaws.com/111122223333/jobs/"}`, "aws_sqs_queue"),
	}
	ix := match.NewIndex(service.Default, items, match.Scope{Account: account})
	for i := range items {
		if got := ix.Uncovered(i); got != "" {
			t.Errorf("item %d: %q", i, got)
		}
	}
	if got := ix.Regions(); !slices.Equal(got, []string{"eu-west-1", "us-east-1", iso, west}) {
		t.Errorf("regions %v", got)
	}
	for region, calls := range map[string]map[string]int{
		"us-east-1": {"https://sqs.us-east-1.amazonaws.com/111122223333/jobs": 0, "https://queue.amazonaws.com/111122223333/jobs": 0},
		"eu-west-1": {"https://sqs-fips.eu-west-1.amazonaws.com/111122223333/jobs": 1},
		iso:         {"https://sqs." + iso + ".c2s.ic.gov/111122223333/jobs/": 2},
		west: {
			"https://vpce-0123-abcd.sqs.us-west-2.vpce.amazonaws.com/111122223333/jobs": 3,
			"https://sqs.us-west-2.api.aws/111122223333/jobs":                           3,
			"https://us-west-2.queue.amazonaws.com/111122223333/jobs":                   3,
		},
	} {
		for url, want := range calls {
			e := wrote(t, "sqs", "SetQueueAttributes", region, `{"queueUrl":"`+url+`"}`)
			if got := matches(ix, e); !slices.Equal(got, []int{want}) {
				t.Errorf("%s in %s: matched %v, want %d", url, region, got, want)
			}
		}
	}
}

// Global Accelerator's calls are recorded in us-west-2, and its ARNs name no
// region: its objects are matched there, and not in the global region. In a
// partition without it they have no region.
func TestRecordedIn(t *testing.T) {
	const accelerator = "arn:aws:globalaccelerator::111122223333:accelerator/0b1c2d3e"
	ix := match.NewIndex(service.Default, []match.Item{item(`{"arn":"`+accelerator+`"}`, "aws_globalaccelerator_accelerator")}, match.Scope{})
	if got := ix.Regions(); !slices.Equal(got, []string{west}) {
		t.Errorf("regions %v", got)
	}
	gov := match.NewIndex(service.Default, []match.Item{
		item(`{"arn":"arn:aws-us-gov:globalaccelerator::111122223333:accelerator/0b1c2d3e"}`, "aws_globalaccelerator_accelerator"),
	}, match.Scope{})
	if got := gov.Uncovered(0); got != match.ReasonNoRegion {
		t.Errorf("another partition: %q", got)
	}
	call := `{"acceleratorArn":"` + accelerator + `","enabled":false}`
	if got := matches(ix, wrote(t, "globalaccelerator", "UpdateAccelerator", west, call)); !slices.Equal(got, []int{0}) {
		t.Errorf("in us-west-2: matched %v", got)
	}
	if got := matches(ix, wrote(t, "globalaccelerator", "UpdateAccelerator", east, call)); got != nil {
		t.Errorf("in us-east-1: matched %v", got)
	}
}

// A Glue call that leaves out the catalog means the account's, and matches
// the tables of that catalog alone.
func TestCatalogOfTheAccount(t *testing.T) {
	ix := match.NewIndex(service.Default, []match.Item{
		item(`{"account_id":"111122223333","region":"us-west-2","catalog_id":"111122223333","database_name":"sales","name":"orders"}`, "aws_glue_catalog_table"),
		item(`{"account_id":"111122223333","region":"us-west-2","catalog_id":"444455556666","database_name":"sales","name":"orders"}`, "aws_glue_catalog_table"),
	}, match.Scope{})
	for _, tt := range []struct {
		call, request string
		want          []int
	}{
		{"DeleteTable", `{"databaseName":"sales","name":"orders"}`, []int{0}},
		{"DeleteTable", `{"catalogId":"444455556666","databaseName":"sales","name":"orders"}`, []int{1}},
		{"DeleteDatabase", `{"name":"sales"}`, []int{0}},
		{"DeleteDatabase", `{"catalogId":"444455556666","name":"sales"}`, []int{1}},
	} {
		if got := matches(ix, wrote(t, "glue", tt.call, west, tt.request)); !slices.Equal(got, tt.want) {
			t.Errorf("%s %s: matched %v, want %v", tt.call, tt.request, got, tt.want)
		}
	}
}

// In the China partition the calls of Organizations, Route 53 and CloudFront
// are recorded in cn-northwest-1, and IAM's in its global region,
// cn-north-1. Elsewhere they are all in the global region.
func TestRecordedInBeforeGlobal(t *testing.T) {
	for _, tt := range []struct{ partition, typ, identity, want string }{
		{"aws-cn", "aws_organizations_organizational_unit", `{"account_id":"111122223333","id":"ou-ab12-cd34"}`, "cn-northwest-1"},
		{"aws-cn", "aws_route53_zone", `{"account_id":"111122223333","zone_id":"Z1"}`, "cn-northwest-1"},
		{"aws-cn", "aws_iam_role", `{"account_id":"111122223333","name":"deployer"}`, "cn-north-1"},
		{"aws", "aws_organizations_organizational_unit", `{"account_id":"111122223333","id":"ou-ab12-cd34"}`, east},
		{"aws-us-gov", "aws_route53_zone", `{"account_id":"111122223333","zone_id":"Z1"}`, "us-gov-west-1"},
	} {
		ix := match.NewIndex(service.Default, []match.Item{item(tt.identity, tt.typ)}, match.Scope{Partition: tt.partition})
		if got := ix.Region(0); got != tt.want {
			t.Errorf("%s in %s: %q, want %q", tt.typ, tt.partition, got, tt.want)
		}
	}
}
