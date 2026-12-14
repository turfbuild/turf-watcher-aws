package match_test

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/turfbuild/turf-watcher-aws/watcher/match"
)

// fixtures are real events and the identities that the Terraform AWS provider
// records for the objects they touched. The account, addresses and names are
// examples.
type fixtures struct {
	index *match.Index
	// types names each item for a reader. The index never sees them.
	types  []string
	events []fixtureEvent
}

type fixtureEvent struct {
	// call is "source:name", and " failed" for a call that did.
	call, id string
	match.Event
}

func loadFixtures(tb testing.TB) fixtures {
	tb.Helper()
	var items []struct {
		Type     string
		Identity json.RawMessage
	}
	readJSON(tb, "../testdata/identities.json", &items)
	var f fixtures
	var identities []string
	for _, it := range items {
		f.types = append(f.types, strings.TrimPrefix(it.Type, "aws_"))
		identities = append(identities, string(it.Identity))
	}
	f.index = match.NewIndex(identities, match.Scope{})

	var records []json.RawMessage
	readJSON(tb, "../testdata/events.json", &records)
	for _, r := range records {
		f.events = append(f.events, decodeEvent(tb, string(r)))
	}
	return f
}

func readJSON(tb testing.TB, path string, into any) {
	tb.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		tb.Fatal(err)
	}
	if err := json.Unmarshal(b, into); err != nil {
		tb.Fatal(err)
	}
}

func decodeEvent(tb testing.TB, body string) fixtureEvent {
	tb.Helper()
	var r struct {
		EventID, EventSource, EventName, ErrorCode, AWSRegion, RecipientAccountID string
		RequestParameters, ResponseElements                                       json.RawMessage
		Resources                                                                 []struct{ ARN string }
	}
	if err := json.Unmarshal([]byte(body), &r); err != nil {
		tb.Fatal(err)
	}
	var arns []string
	for _, res := range r.Resources {
		arns = append(arns, res.ARN)
	}
	v, err := match.NewValues(r.RequestParameters, r.ResponseElements, arns)
	if err != nil {
		tb.Fatal(err)
	}
	e := fixtureEvent{
		call:  strings.TrimSuffix(r.EventSource, ".amazonaws.com") + ":" + r.EventName,
		id:    r.EventID,
		Event: match.Event{Account: r.RecipientAccountID, Region: r.AWSRegion, Values: v},
	}
	if r.ErrorCode != "" {
		e.call += " failed"
	}
	return e
}

func (f fixtures) matched(e match.Event) string {
	var types []string
	for _, i := range f.index.Match(e) {
		types = append(types, f.types[i])
	}
	slices.Sort(types)
	return strings.Join(types, " ")
}

// bucketTypes share one identity, so an event on any of them matches all.
const bucketTypes = "s3_bucket s3_bucket_public_access_block s3_bucket_server_side_encryption_configuration s3_bucket_versioning"

// TestFixtures has an entry for every event, the failed and ignored ones too:
// dropping those is the trail's business. The comments mark the matches on
// objects that were only mentioned.
func TestFixtures(t *testing.T) {
	want := map[string]string{
		"ec2:AssociateRouteTable":           "route_table route_table_association subnet",
		"ec2:AttachInternetGateway":         "internet_gateway vpc",
		"ec2:AuthorizeSecurityGroupEgress":  "security_group",
		"ec2:AuthorizeSecurityGroupIngress": "security_group",
		// The key pair's name is also the value of a tag in these.
		"ec2:CreateInternetGateway": "internet_gateway key_pair",
		"ec2:CreateRouteTable":      "key_pair route_table vpc",
		"ec2:CreateSecurityGroup":   "key_pair security_group vpc",
		"ec2:CreateSubnet":          "key_pair subnet vpc",
		"ec2:CreateVpc":             "key_pair vpc",
		// The gateway is the route's target.
		"ec2:CreateRoute": "internet_gateway route_table",
		// These name only the VPC's default group, ACL and route table.
		"ec2:CreateVpcResourceCreation": "",
		"ec2:DeleteVpcResourceDeletion": "",
		"ec2:DeleteInternetGateway":     "internet_gateway",
		"ec2:DeleteKeyPair":             "key_pair",
		"ec2:DeleteNetworkInterface":    "",
		"ec2:DeleteRouteTable":          "route_table",
		"ec2:DeleteSecurityGroup":       "security_group",
		"ec2:DeleteSubnet":              "subnet",
		"ec2:DeleteVpc":                 "vpc",
		"ec2:DetachInternetGateway":     "internet_gateway vpc",
		"ec2:DisassociateRouteTable":    "route_table_association",
		"ec2:ImportKeyPair":             "key_pair",
		"ec2:ModifySubnetAttribute":     "subnet",
		"ec2:ModifyVpcAttribute":        "vpc",
		"ec2:RevokeSecurityGroupEgress": "security_group",
		// An instance names everything that it is launched into.
		"ec2:RunInstances":                "instance key_pair security_group subnet vpc",
		"ec2:SharedSnapshotVolumeCreated": "",
		"ec2:TerminateInstances":          "instance",

		// Recorded in us-east-1. The identities name no region.
		"iam:CreateAccessKey":             "iam_user",
		"iam:CreateOpenIDConnectProvider": "iam_openid_connect_provider",
		"iam:CreateUser":                  "iam_user",
		"iam:PutRolePolicy":               "iam_role iam_role_policy",
		"iam:PutUserPolicy":               "iam_user iam_user_policy",
		"iam:UpdateAssumeRolePolicy":      "iam_role",
		// On roles and providers that are not in the watch set.
		"iam:AddClientIDToOpenIDConnectProvider":      "",
		"iam:AttachRolePolicy":                        "",
		"iam:CreateRole":                              "",
		"iam:DeleteOpenIDConnectProvider":             "",
		"iam:DeleteRole":                              "",
		"iam:DeleteRolePolicy":                        "",
		"iam:DetachRolePolicy":                        "",
		"iam:RemoveClientIDFromOpenIDConnectProvider": "",

		"kms:CreateGrant": "",
		"kms:RetireGrant": "",

		"lambda:AddPermission20150331v2":    "lambda_function lambda_permission",
		"lambda:RemovePermission20150331v2": "lambda_function lambda_permission",
		"lambda:DeleteFunction20150331":     "lambda_function",
		// A function's URL has no identity, so only the function matches.
		"lambda:CreateFunctionUrlConfig": "lambda_function",
		"lambda:DeleteFunctionUrlConfig": "lambda_function",
		// The answer names the group that the function logs to.
		"lambda:UpdateFunctionConfiguration20150331v2": "cloudwatch_log_group lambda_function",
		"lambda:CreateFunction20150331":                "",
		"lambda:UpdateFunctionCode20150331v2":          "",

		"logs:CreateLogGroup":  "cloudwatch_log_group",
		"logs:CreateLogStream": "cloudwatch_log_group",
		"logs:DeleteLogGroup":  "cloudwatch_log_group",

		"s3:CreateBucket":               bucketTypes,
		"s3:PutBucketEncryption":        bucketTypes,
		"s3:PutBucketPublicAccessBlock": bucketTypes,
		"s3:PutBucketVersioning":        bucketTypes,
		// On another bucket.
		"s3:DeleteBucket":     "",
		"s3:PutBucketPolicy":  "",
		"s3:PutBucketTagging": "",

		"signin:ConsoleLogin": "",

		"ssm:DeleteParameter":         "ssm_parameter",
		"ssm:PutParameter":            "ssm_parameter",
		"ssm:RegisterManagedInstance": "instance",

		"ec2:DetachInternetGateway failed":                    "",
		"ec2:RevokeSecurityGroupEgress failed":                "security_group",
		"lambda:AddPermission20150331v2 failed":               "",
		"lambda:CreateFunction20150331 failed":                "lambda_function",
		"lambda:UpdateFunctionConfiguration20150331v2 failed": "",
		"logs:CreateLogStream failed":                         "cloudwatch_log_group",
		"ssm:DeleteParameter failed":                          "ssm_parameter",
	}

	f := loadFixtures(t)
	for _, e := range f.events {
		w, ok := want[e.call]
		if !ok {
			t.Errorf("no expectation for %s", e.call)
			continue
		}
		if got := f.matched(e.Event); got != w {
			t.Errorf("%s (%s) matched %q, want %q", e.call, e.id, got, w)
		}
		// The same objects in another account or region are other objects.
		other := e.Event
		other.Account = "444455556666"
		if got := f.matched(other); got != "" {
			t.Errorf("%s in another account matched %q", e.call, got)
		}
		other = e.Event
		other.Region = "eu-central-1"
		if got := f.matched(other); got != "" {
			t.Errorf("%s in another region matched %q", e.call, got)
		}
	}
	if got := f.index.Regions(); !slices.Equal(got, []string{"us-east-1", "us-west-2"}) {
		t.Errorf("regions %v", got)
	}
}
