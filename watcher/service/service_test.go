package service

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/turfbuild/turf-watcher-aws/watcher/trail"
)

func readJSON(t *testing.T, path string, into any) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, into); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

func (s *Service) name() string { return strings.TrimSuffix(s.Source, ".amazonaws.com") }

// reasons are why a service's calls have no rule, by call.
func (s *Service) reasons(t *testing.T) map[string]string {
	out := map[string]string{}
	for _, lists := range []map[string][]string{s.NotMapped, s.Ignored} {
		for why, calls := range lists {
			if why == "" {
				t.Errorf("%s: calls with no reason: %v", s.name(), calls)
			}
			for _, call := range calls {
				if out[call] != "" {
					t.Errorf("%s: %s is listed twice", s.name(), call)
				}
				out[call] = why
			}
		}
	}
	return out
}

// Every call of a service that writes is in a rule or has a reason not to be.
// The calls are AWS's own list: see hack/service-reference.sh.
func TestEveryWriteIsAccountedFor(t *testing.T) {
	for _, s := range All() {
		var reference struct{ Writes []string }
		readJSON(t, "testdata/reference/"+s.name()+".json", &reference)
		if len(reference.Writes) == 0 {
			t.Fatalf("%s: the reference has %d writes", s.name(), len(reference.Writes))
		}
		inRule := map[string]bool{}
		for _, r := range s.Rules {
			for _, call := range slices.Concat(r.Calls, r.GoesWith) {
				inRule[call] = true
			}
		}
		reasons := s.reasons(t)
		known := map[string]bool{}
		for _, operation := range reference.Writes {
			call := s.call(operation)
			known[call] = true
			if !inRule[call] && reasons[call] == "" {
				t.Errorf("%s: %s has no rule, and no reason for that", s.name(), call)
			}
			if inRule[call] && reasons[call] != "" {
				t.Errorf("%s: %s is in a rule and is listed as %q", s.name(), call, reasons[call])
			}
		}
		for _, recorded := range s.Recorded {
			known[recorded] = true
		}
		for _, event := range s.Internal {
			if known[event] {
				t.Errorf("%s: %s is an operation", s.name(), event)
			}
			known[event] = true
			if !inRule[event] && reasons[event] == "" {
				t.Errorf("%s: %s has no rule, and no reason for that", s.name(), event)
			}
		}
		for call := range maps.Keys(inRule) {
			if !known[call] {
				t.Errorf("%s: a rule has %s, which AWS does not list", s.name(), call)
			}
		}
		for call := range reasons {
			if !known[call] {
				t.Errorf("%s: %s is listed, and not by AWS", s.name(), call)
			}
		}
	}
}

// Every type that the provider gives an identity has a rule, a reason not to, or
// a place in unmapped, and a rule reads exactly the attributes that the identity
// has. The identities are all of the provider's: see hack/identities.sh.
func TestEveryIdentityIsAccountedFor(t *testing.T) {
	var identities map[string][]string
	readJSON(t, "testdata/reference/identities.json", &identities)
	ruled := map[string]bool{}
	for _, s := range All() {
		for typ := range s.Identities {
			if identities[typ] == nil {
				t.Errorf("%s is read and has no identity", typ)
			}
		}
		for _, r := range s.Rules {
			ruled[r.Type] = true
			attrs, ok := identities[r.Type]
			if !ok {
				t.Errorf("a rule for %s, which has no identity", r.Type)
				continue
			}
			// An identity without an account is an ARN or a queue's URL, which
			// says where its object is.
			located := !slices.Contains(attrs, "account_id")
			if s.Global && slices.Contains(attrs, "region") || !s.Global && !located && !slices.Contains(attrs, "region") {
				t.Errorf("%s: the service is global %v, and the identity has %v", r.Type, s.Global, attrs)
			}
			// A service whose calls are recorded in a region of its own has
			// identities that say no region of theirs.
			if len(s.RecordedIn) > 0 && slices.Contains(attrs, "region") {
				t.Errorf("%s: recorded in %v, and the identity has %v", r.Type, s.RecordedIn, attrs)
			}
			want := s.Identities[r.Type]
			if want == nil {
				want = Fields{}
				for _, a := range attrs {
					if a != "account_id" && a != "region" {
						want[a] = nil
					}
				}
			}
			for name := range r.Identity {
				if _, ok := want[name]; !ok {
					t.Errorf("%s: a rule has %s, and the identity has %v", r.Type, name, attrs)
				}
			}
			for _, name := range r.Absent {
				if _, ok := want[name]; !ok || r.Identity[name] != nil {
					t.Errorf("%s: a rule has %s as absent, and the identity has %v", r.Type, name, attrs)
				}
			}
			if len(r.Calls) > 0 && len(r.Identity)+len(r.Absent) != len(want) {
				t.Errorf("%s: a rule for %v has only a part of the identity, %v", r.Type, r.Calls, attrs)
			}
		}
	}
	// A type that is not mapped yet is listed as such, by name. A new one is in
	// no list, and fails here until it has a rule, a reason, or a place there.
	listed := map[string]string{}
	for _, s := range All() {
		for typ := range s.Without {
			listed[typ] = "without"
		}
	}
	for service, types := range unmapped {
		if !slices.IsSorted(types) {
			t.Errorf("unmapped %s: out of order", service)
		}
		for _, typ := range types {
			switch {
			case identities[typ] == nil:
				t.Errorf("%s is listed as not mapped yet, and the provider has no identity for it: drop it", typ)
			case ruled[typ] || listed[typ] == "without":
				t.Errorf("%s is listed as not mapped yet, and has a rule or a reason: drop it from unmapped", typ)
			case listed[typ] != "":
				t.Errorf("%s is listed as not mapped yet more than once", typ)
			}
			listed[typ] = service
		}
	}
	for _, typ := range slices.Sorted(maps.Keys(identities)) {
		why := Default.Covered(typ)
		if ruled[typ] != (why == "") || !ruled[typ] && listed[typ] == "without" && !strings.Contains(why, ": ") {
			t.Errorf("%s: a rule %v, and covered says %q", typ, ruled[typ], why)
		}
		if !ruled[typ] && listed[typ] == "" {
			t.Errorf("%s has an identity, no rule and no reason, and is not listed as not mapped yet", typ)
		}
	}
}

// The rules are data, so a mistake in them does not fail to compile.
func TestRulesAreWellFormed(t *testing.T) {
	for _, s := range All() {
		check := func(typ string, fields Fields, roots ...string) {
			for name, from := range fields {
				if len(from) == 0 {
					t.Errorf("%s: nowhere to find %s", typ, name)
				}
				for _, f := range from {
					root, _, _ := strings.Cut(f.Path, ".")
					if len(roots) > 0 && !slices.Contains(roots, root) || f.Path == "" {
						t.Errorf("%s: path %q", typ, f.Path)
					}
					if f.Format != "" && formats[f.Format] == nil {
						t.Errorf("%s: format %q", typ, f.Format)
					}
					if strings.Contains(f.Path+string(f.Format), "TODO") {
						t.Errorf("%s: a draft's TODO is left at %q %q", typ, f.Path, f.Format)
					}
				}
			}
		}
		for _, r := range s.Rules {
			check(r.Type, r.Identity, "request", "response", "resources[]", "additional", "account")
			for _, calls := range [][]string{r.Calls, r.GoesWith, r.Seen} {
				if !slices.IsSorted(calls) || len(slices.Compact(slices.Clone(calls))) != len(calls) {
					t.Errorf("%s: calls out of order or repeated: %v", r.Type, calls)
				}
			}
			for _, name := range r.Optional {
				if r.Identity[name] == nil {
					t.Errorf("%s: %s is optional and not there", r.Type, name)
				}
			}
			for name, value := range r.Defaults {
				if r.Identity[name] == nil || value == "" || slices.Contains(r.Optional, name) {
					t.Errorf("%s: %s has a default %q, and is not there, or is optional", r.Type, name, value)
				}
			}
			for _, call := range r.Seen {
				if !slices.Contains(slices.Concat(r.Calls, r.GoesWith), call) {
					t.Errorf("%s: %s was seen and is not in the rule", r.Type, call)
				}
			}
		}
		for typ, fields := range s.Identities {
			check(typ, fields)
		}
		// hack/draft-rules marks with TODO what a reviewer must decide.
		reasons := slices.Concat(slices.Collect(maps.Keys(s.NotMapped)), slices.Collect(maps.Keys(s.Ignored)),
			slices.Collect(maps.Values(s.Without)))
		for _, forms := range s.Unnamed {
			for _, f := range forms {
				reasons = append(reasons, f.Why)
			}
		}
		for _, why := range reasons {
			if strings.Contains(why, "TODO") {
				t.Errorf("%s: a draft's TODO is left: %q", s.name(), why)
			}
		}
		for call, forms := range s.Unnamed {
			if len(forms) == 0 || !slices.ContainsFunc(s.Rules, func(r Rule) bool { return slices.Contains(slices.Concat(r.Calls, r.GoesWith), call) }) {
				t.Errorf("%s: %s is said not to name its object: no form, or no rule has it", s.name(), call)
			}
			for _, f := range forms {
				_, bad := path.Match(f.Resource, "")
				given := 0
				for _, v := range []string{f.Resource, f.Value, f.Prefix} {
					if v != "" {
						given++
					}
				}
				if f.At == "" || f.Why == "" || given > 1 || bad != nil {
					t.Errorf("%s: %s: the form %+v needs a place, a reason, and at most one of a valid pattern, a value and a prefix", s.name(), call, f)
				}
			}
		}
	}
}

// Some calls have a form that names their object in no way that a rule can
// read. They are unnamed, and known to be in that form only: a call that the
// rules get wrong is not, nor one in a form that is not listed.
func TestKnownNotToNameTheirObject(t *testing.T) {
	const (
		eks = "arn:aws:eks:us-west-2:111122223333:"
		rds = "arn:aws:rds:us-west-2:111122223333:"
		api = "arn:aws:apigateway:us-west-2::"
	)
	for _, tt := range []struct {
		source, name, request, response string
		form                            string // "" when not known
	}{
		{"ec2", "ModifyImageAttribute", `{"imageId":"ami-1","description":{"value":"new"}}`, "", "request.description.value"},
		{"ec2", "ModifyImageAttribute", `{"imageId":"ami-1","productCodes":{"items":[{"productCode":"p"}]}}`, "", ""},
		{"ec2", "DeleteKeyPair", `{"keyPairId":"key-1"}`, "", "request.keyPairId"},
		{"ssm", "DeleteAssociation", `{"name":"patch","instanceId":"i-1"}`, "", "request.instanceId"},
		{"autoscaling", "TerminateInstanceInAutoScalingGroup", `{"instanceId":"i-1"}`, "", "request.instanceId"},
		{"autoscaling", "DeleteScheduledAction", `{"serviceNamespace":"ecs","scheduledActionName":"s","resourceId":"service/c/s","scalableDimension":"ecs:service:DesiredCount"}`, "", "request.serviceNamespace"},
		{"autoscaling", "DeleteScheduledAction", `{"scheduledActionName":"s"}`, "", ""},
		{"sns", "Subscribe", `{"topicArn":"arn:aws:sns:us-west-2:111122223333:t"}`, `{"subscriptionArn":"pending confirmation"}`, "response.subscriptionArn pending confirmation"},
		{"sns", "Subscribe", `{"topicArn":"arn:aws:sns:us-west-2:111122223333:t"}`, `{"subscriptionArn":"arn:aws:sns:us-west-2:111122223333"}`, ""},
		{"rds", "CreateGlobalCluster", `{"globalClusterIdentifier":"g","engine":"aurora-postgresql"}`, "", "request.engine"},
		{"rds", "CreateGlobalCluster", `{"globalClusterIdentifier":"g","sourceDBClusterIdentifier":"aurora"}`, "", ""},
		{"rds", "SwitchoverBlueGreenDeployment", `{"blueGreenDeploymentIdentifier":"bgd-1"}`, "", "request.blueGreenDeploymentIdentifier"},
		{"logs", "AssociateKmsKey", `{"resourceIdentifier":"arn:aws:logs:us-west-2:111122223333:query-result:*"}`, "", "request.resourceIdentifier query-result:*"},
		{"logs", "AssociateKmsKey", `{"resourceIdentifier":"arn:aws:logs:us-west-2:111122223333:destination:d"}`, "", ""},
		{"cloudfront", "UpdateDomainAssociation", `{"domain":"www.example.com","targetResource":{"distributionTenantId":"dt-1"}}`, "", "request.targetResource.distributionTenantId"},
		{"apigateway", "CreateDeployment", `{"apiId":"a1","stageName":"prod"}`, `{"deploymentId":"d1"}`, "request.apiId"},
		// The rules find an ARN where they look, of a kind that they do not
		// read: known for the kinds listed, and for no other.
		{"eks", "TagResource", `{"resourceArn":"` + eks + `capability/prod/argocd/c-1"}`, "", "request.resourceArn capability/"},
		{"eks", "UntagResource", `{"resourceArn":"` + eks + `eks-anywhere-subscription/s-1"}`, "", "request.resourceArn eks-anywhere-subscription/"},
		{"eks", "TagResource", `{"resourceArn":"` + eks + `capability"}`, "", ""},
		{"eks", "TagResource", `{"resourceArn":"` + eks + `widget/prod/w-1"}`, "", ""},
		{"eks", "TagResource", `{"resourceArn":"capability/prod/argocd/c-1"}`, "", ""},
		{"cloudfront", "UntagResource", `{"resource":"arn:aws:cloudfront::111122223333:key-value-store/0b3c"}`, "", "request.resource key-value-store/"},
		{"cloudfront", "TagResource", `{"resource":"arn:aws:cloudfront::111122223333:function/f"}`, "", ""},
		{"acm", "UntagResource", `{"resourceArn":"arn:aws:acm:us-west-2:111122223333:acme-endpoint/e-1/acme-domain-validation/v-1"}`, "", "request.resourceArn acme-endpoint/"},
		{"apigateway", "TagResource", `{"resourceArn":"` + api + `/restapis/r1/stages/prod"}`, "", "request.resourceArn /restapis/*/stages/"},
		{"apigateway", "TagResource", `{"resourceArn":"` + api + `/restapis/r1/resources/x"}`, "", ""},
		{"apigateway", "TagResource", `{"resource-arn":"` + api + `/apis/a1/stages/prod"}`, "", "request.resource-arn /apis/*/stages/"},
		{"apigateway", "UntagResource", `{"resourceArn":"` + api + `/usageplans/u1"}`, "", "request.resourceArn /usageplans/"},
		{"ecs", "TagResource", `{"resourceArn":"arn:aws:ecs:us-west-2:111122223333:task/prod/t1"}`, "", "request.resourceArn task/"},
		{"ecs", "TagResource", `{"resourceArn":"arn:aws:ecs:us-west-2:111122223333:task-set/prod/web/ts-1"}`, "", ""},
		{"lambda", "TagResource20170331v2", `{"resource":"arn:aws:lambda:us-west-2:111122223333:code-signing-config:csc-1"}`, "", "request.resource code-signing-config:*"},
		{"lambda", "TagResource20170331v2", `{"resource":"arn:aws:lambda:us-west-2:111122223333:layer:l"}`, "", ""},
		{"rds", "AddTagsToResource", `{"resourceName":"` + rds + `snapshot:s-1"}`, "", "request.resourceName snapshot:*"},
		{"backup", "TagResource", `{"resourceArn":"arn:aws:backup:us-west-2:111122223333:recovery-point:rp-1"}`, "", "request.resourceArn recovery-point:*"},
		{"backup", "TagResource", `{"resourceArn":"arn:aws:backup:us-west-2:111122223333:accesspoint/ap-1"}`, "", "request.resourceArn accesspoint/"},
		{"batch", "TagResource", `{"resourceArn":"arn:aws:batch:us-west-2:111122223333:job-queue/nightly/quota-share/q"}`, "", "request.resourceArn job-queue/*/quota-share/"},
		{"batch", "UntagResource", `{"resourceArn":"arn:aws:batch:us-west-2:111122223333:consumable-resource/licences"}`, "", "request.resourceArn consumable-resource/"},
		{"batch", "TagResource", `{"resourceArn":"arn:aws:batch:us-west-2:111122223333:service-environment/se"}`, "", "request.resourceArn service-environment/"},
		{"batch", "TagResource", `{"resource-arn":"arn:aws:batch:us-west-2:111122223333:compute-environment/ce"}`, "", "request.resource-arn compute-environment/"},
		// Or an ID of a kind that no rule reads, and no other.
		{"organizations", "TagResource", `{"resourceId":"r-ab12"}`, "", "request.resourceId r-"},
		{"organizations", "UntagResource", `{"resourceId":"rp-0123abcd"}`, "", "request.resourceId rp-"},
		{"organizations", "TagResource", `{"resourceId":"r-"}`, "", ""},
		{"organizations", "TagResource", `{"resourceId":"x-ab12"}`, "", ""},
		{"rds", "RemoveTagsFromResource", `{"resourceName":"` + rds + `widget:w-1"}`, "", ""},
		{"s3", "TagResource", `{"resourceArn":"arn:aws:s3:us-west-2:111122223333:access-grants/default/grant/g-1"}`, "", "request.resourceArn access-grants/"},
		// A rule has it, and here the event is cut short.
		{"lambda", "DeleteFunctionCodeSigningConfig20200630", `null`, "", ""},
	} {
		response := tt.response
		if response == "" {
			response = "null"
		}
		e := event(t, fmt.Sprintf(`{"eventID":"e","eventTime":"2026-11-20T07:07:17Z","eventSource":"%s.amazonaws.com","eventName":%q,
			"awsRegion":"us-west-2","recipientAccountId":"111122223333","requestParameters":%s,"responseElements":%s}`, tt.source, tt.name, tt.request, response))
		if _, outcome := Default.Resolve(e); outcome != Unnamed {
			t.Errorf("%s %s: %s, want unnamed", tt.name, tt.request, outcome)
		}
		if why, form := Default.Known(e); form != tt.form || (why != "") != (tt.form != "") {
			t.Errorf("%s %s: known in the form %q for %q, want %q", tt.name, tt.request, form, why, tt.form)
		}
	}
}

// event decodes a CloudTrail record as the tail does.
func event(t *testing.T, record string) trail.Event {
	t.Helper()
	e, err := trail.Decode(record)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// The README lists the covered types.
func TestReadmeListsTheTypes(t *testing.T) {
	b, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	_, after, _ := strings.Cut(string(b), "| Service | Resource types |")
	table, _, _ := strings.Cut(after, "\n\n")
	var listed []string
	for i, s := range strings.Split(table, "`") {
		if i%2 == 1 {
			listed = append(listed, s)
		}
	}
	var ruled []string
	for _, s := range All() {
		for _, r := range s.Rules {
			ruled = append(ruled, r.Type)
		}
	}
	slices.Sort(listed)
	slices.Sort(ruled)
	if ruled = slices.Compact(ruled); !slices.Equal(listed, ruled) {
		t.Errorf("the README lists\n%v\nand the rules have\n%v", listed, ruled)
	}
}

// Two services with one event source would hide one another's rules, as
// Neptune and DocumentDB would RDS's: New refuses them.
func TestNewRefusesASharedSource(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("New took two services with one source")
		}
	}()
	New([]Service{{Source: "rds.amazonaws.com"}, {Source: "rds.amazonaws.com"}})
}

// Attributes from the elements of one list are read element by element, in any
// letter case of the list's path, as paths are read.
func TestSharedListInAnyCase(t *testing.T) {
	var root map[string]any
	if err := json.Unmarshal([]byte(`{"request":{"items":[{"a":"1","b":"x"},{"a":"2","b":"y"}]}}`), &root); err != nil {
		t.Fatal(err)
	}
	got := product(root, Fields{"a": {{"request.Items[].a", ""}}, "b": {{"request.items[].b", ""}}}, nil)
	var pairs []string
	for _, a := range got {
		pairs = append(pairs, a["a"]+a["b"])
	}
	slices.Sort(pairs)
	if !slices.Equal(pairs, []string{"1x", "2y"}) {
		t.Errorf("read %v", pairs)
	}
}
