// Package service knows which AWS API calls write which Terraform resources,
// one file for each AWS service.
//
// A rule names a resource type, the calls that write an object of it, and where
// in a call the attributes of the object's identity are. The watcher builds an
// identity from a call and looks it up. It never searches an event for names,
// and there is no rule for "anything else": a type or a call without a rule is
// reported as such.
//
// The rules are plain data, so that a program can write and check them. What
// data cannot say is in the formats: a few named functions, each for a spelling
// that AWS documents.
package service

import (
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/turfbuild/turf-watcher-aws/watcher/trail"
)

// Service is what is known of one AWS service.
type Service struct {
	// Source is its eventSource in CloudTrail.
	Source string
	// Global: the service's calls are recorded in the partition's global
	// region, and its identities name no region.
	Global bool
	// RecordedIn is where each partition records the service's calls, by
	// partition, for a service whose identities name no region and whose
	// calls are not recorded in the partition's global region: Global
	// Accelerator's are in us-west-2, and Organizations' in aws-cn are in
	// cn-northwest-1, where IAM's are in cn-north-1. In a partition that is
	// not here, a global service's objects are in the global region, and any
	// other's have no region.
	RecordedIn map[string]string
	// DatedNames: the service adds a date to the names of its events, as in
	// UpdateFunctionCode20150331v2. The date is dropped.
	DatedNames bool
	// Wrapped: the service records its newer calls as the XML documents that they
	// are. The request is then the one member CreateNatGatewayRequest of the
	// event's request, and the response is CreateNatGatewayResponse. Paths start
	// inside it. A list is there under the name of its elements, one element
	// stands for itself, and a string in a list is the content of an object:
	// request.FlowLogId[].content.
	Wrapped bool
	// Recorded are the events that do not have the name of their API
	// operation, by operation. The rules and lists here use the event's name.
	Recorded map[string]string
	// Internal are events of what the service does by itself. They are not
	// operations of its API, and they name their objects only in the event's
	// resources.
	Internal []string

	Rules []Rule
	// Identities say how to read an identity whose attributes have more than
	// one spelling, or are not what a call names. Paths start in the identity.
	// A type that is not here is read as it is.
	Identities map[string]Fields

	// Unnamed are the forms of a rule's calls in which nothing names the
	// object as a rule can read it, such as the ARN of a kind that no rule
	// reads or an ID of a kind that none does, by call. Resolve answers
	// Unnamed for such a call, and Known gives the reason only if the event
	// has one of these forms: any other is a miss of the rules.
	Unnamed map[string][]Form

	// Without are the types that have an identity and no rule, with the
	// reason.
	Without map[string]string
	// NotMapped are calls that write something no rule covers, by reason.
	NotMapped map[string][]string
	// Ignored are calls that change nothing a configuration holds, by reason.
	Ignored map[string][]string
}

// Form is a form of a call that names nothing a rule can read, told by one
// place in its event.
type Form struct {
	// At is the place: a path as in From.
	At string
	// Resource is the kind of ARN that the place has: a pattern of the ARN's
	// resource, what follows its account, as path.Match takes it. A pattern
	// that ends in / matches the start of the resource, so that capability/
	// is every ARN of a capability and what it has. Value is instead the
	// value that the place has, and Prefix the start of one that has more
	// after it: an ID of a kind, as r- of an Organizations root. Without any
	// of them, any value there will do.
	Resource, Value, Prefix string
	// Why is the reason.
	Why string
}

// kinds are the forms of a call that has an ARN of one of these kinds at a
// place, for one reason.
func kinds(at, why string, resources ...string) []Form {
	out := make([]Form, len(resources))
	for i, r := range resources {
		out[i] = Form{At: at, Resource: r, Why: why}
	}
	return out
}

// has reports whether a value at the form's place is of the form.
func (f Form) has(v string) bool {
	switch {
	case f.Value != "":
		return v == f.Value
	case f.Prefix != "":
		return len(v) > len(f.Prefix) && strings.HasPrefix(v, f.Prefix)
	case f.Resource == "":
		return true
	}
	p := strings.SplitN(v, ":", 6)
	if len(p) < 6 || p[0] != "arn" {
		return false
	}
	resource, pattern := p[5], f.Resource
	if prefix, ok := strings.CutSuffix(pattern, "/"); ok {
		n := strings.Count(prefix, "/") + 1
		parts := strings.SplitN(resource, "/", n+1)
		if len(parts) <= n || parts[n] == "" {
			return false
		}
		resource, pattern = strings.Join(parts[:n], "/"), prefix
	}
	ok, _ := path.Match(pattern, resource)
	return ok
}

// String spells a form for the log and to tell it from the others.
func (f Form) String() string {
	return strings.TrimSpace(f.At + " " + f.Resource + f.Value + f.Prefix)
}

// Rule says which calls write an object of one type, and how they name it. A
// type may have several.
type Rule struct {
	// Type is the Terraform resource type.
	Type string
	// Identity is where a call has each attribute of the identity, but for
	// account_id and region, which are the event's.
	Identity Fields
	// Absent are the attributes that the identity of such an object does not
	// have: some types are identified by one of several attributes.
	Absent []string
	// Optional are the attributes that a call may leave out. The object is then
	// the one whose identity has none.
	Optional []string
	// Defaults are the values of attributes that a call may leave out, as AWS
	// takes them then: ECS's cluster is the one named default. A default
	// stands for an attribute that no place has anything at, so that a value
	// of another kind is not taken for an argument left out. A place whose
	// format may lack the attribute in a value that is right, such as a
	// service's name, which has no cluster, does not count.
	Defaults map[string]string
	// When are values that a call must have, by path: a call that writes
	// several kinds of object says which one.
	When map[string]string
	// Unless are places where a call must have nothing: it then writes only a
	// part of what it names.
	Unless []From
	// Region is where a call names the region of the object it writes, when
	// that may be another than the call's: a global database made in one
	// region from a cluster in another. Empty, or nothing there: the call's.
	Region []From
	// Calls write the one object they name.
	Calls []string
	// GoesWith are calls that name a parent and take the object along. They
	// match every object that has the attributes the call does name.
	GoesWith []string
	// Seen are the calls among these of which a real event in testdata, one
	// that did not fail, has an object of this type where this rule looks for
	// one. The others are drawn from the API's model.
	Seen []string
}

// Fields are the attributes of an identity.
type Fields map[string][]From

// From is one place to find an attribute. Of several, the first that has it
// counts.
type From struct {
	// Path starts with request, response, resources[] or additional, the
	// event's additionalEventData, or is account: the account that the call
	// was recorded in, which some APIs take when an argument is left out, as
	// Glue does a catalog. In Service.Identities it
	// starts with the name of an attribute. Its steps are separated by dots, and [] takes each
	// element of a list: request.names[]. Letter case does not matter, since
	// CloudTrail's is not always the API's.
	Path string
	// Format reads the attribute out of the value there. Empty takes it as it
	// is.
	Format Format
}

// Object is an object that a call wrote.
type Object struct {
	Type string
	// Attributes are the identity's, without account_id and region and without
	// any that is null.
	Attributes map[string]string
	// Partial: the call named only these attributes, and wrote every object
	// that has them.
	Partial bool
	// Region is the object's region when the call names one other than its
	// own. Empty: the call's.
	Region string
}

// Outcome is what the rules say of a call.
type Outcome string

const (
	// Mapped: a rule has the call.
	Mapped Outcome = "mapped"
	// Unnamed: a rule has the call, and the event does not name the object
	// where the rule looks, or names there one of a kind that no rule reads.
	// The rule is wrong, the event is cut short, or the call has a form that
	// names it in no way that a rule can read: Known says.
	Unnamed Outcome = "unnamed"
	// NoRule: the service has rules, and neither they nor its lists have the
	// call.
	NoRule Outcome = "no_rule"
	// NotMapped: the call writes something that no rule covers, and the
	// service's NotMapped says what. Known gives the reason.
	NotMapped Outcome = "not_mapped"
	// Ignored: the call changes nothing a configuration holds, and the
	// service's Ignored says why.
	Ignored Outcome = "ignored"
	// OtherService: no rules for this service.
	OtherService Outcome = "other_service"
)

// Registry is a set of services.
type Registry struct {
	services map[string]*compiled
	types    map[string]*Service
	takenBy  map[string]bool // types with a GoesWith
	without  map[string]string
}

type compiled struct {
	*Service
	rules   map[string][]*Rule // by call
	partial map[string][]*Rule // by call that goes with
	// listed are the outcomes of the calls in NotMapped and Ignored, and
	// notMapped the reasons of the first.
	listed    map[string]Outcome
	notMapped map[string]string
}

// All are the services with rules.
func All() []Service {
	return []Service{
		lambda, iam, ssm, s3, logs, ec2, kms, sqs, secretsmanager, ecr, eks, ecs, dynamodb, sns, monitoring,
		apigateway,
		elasticloadbalancing,
		rds,
		autoscaling,
		cloudfront,
		route53,
		acm,
		events,
		kinesis,
		firehose,
		states,
		scheduler,
		cloudtrail,
		batch,
		codepipeline,
		codebuild,
		elasticfilesystem,
		backup,
		ram,
		glue,
		wafv2,
		kafka,
		globalaccelerator,
		aoss,
		organizations,
		sso,
		securityhub,
	}
}

// Default is the registry of All.
var Default = New(All())

// New makes a registry. It panics if two services have one Source, since the
// rules of one would hide the other's: services that CloudTrail records under
// one source are one Service here.
func New(services []Service) *Registry {
	r := &Registry{services: map[string]*compiled{}, types: map[string]*Service{}, takenBy: map[string]bool{}, without: map[string]string{}}
	for i := range services {
		s := &services[i]
		if r.services[s.Source] != nil {
			panic("service: two services have the source " + s.Source)
		}
		c := &compiled{Service: s, rules: map[string][]*Rule{}, partial: map[string][]*Rule{}, listed: map[string]Outcome{}, notMapped: map[string]string{}}
		for j := range s.Rules {
			rule := &s.Rules[j]
			r.types[rule.Type] = s
			for _, call := range rule.Calls {
				c.rules[call] = append(c.rules[call], rule)
			}
			for _, call := range rule.GoesWith {
				c.partial[call] = append(c.partial[call], rule)
				r.takenBy[rule.Type] = true
			}
		}
		for why, calls := range s.NotMapped {
			for _, call := range calls {
				c.listed[call], c.notMapped[call] = NotMapped, why
			}
		}
		for _, calls := range s.Ignored {
			for _, call := range calls {
				c.listed[call] = Ignored
			}
		}
		maps.Copy(r.without, s.Without)
		r.services[s.Source] = c
	}
	return r
}

// Resolve answers the objects that a call wrote.
func (r *Registry) Resolve(e trail.Event) ([]Object, Outcome) {
	s := r.services[e.Source]
	if s == nil {
		return nil, OtherService
	}
	name := s.call(e.Name)
	direct, partial := s.rules[name], s.partial[name]
	if len(direct)+len(partial) == 0 {
		if listed, ok := s.listed[name]; ok {
			return nil, listed
		}
		return nil, NoRule
	}

	var out []Object
	// other: some rule does not apply, so the call may be of a kind that no
	// rule covers. found: some rule that applies found what it looks for.
	other, found := false, false
	root := s.root(e)
	for _, rule := range direct {
		objects, applies, there := rule.build(root, false)
		other, found = other || !applies, found || there
		out = append(out, objects...)
	}
	for _, rule := range partial {
		objects, applies, _ := rule.build(root, true)
		other = other || !applies
		out = append(out, objects...)
	}
	// A call whose rules found their places and built nothing from them has a
	// value of another kind there, such as the ARN of an object that no rule
	// covers: it is unnamed too, so that it is logged and Known can say why.
	// So is a call that built nothing and has one of its Unnamed forms, though
	// a rule did not apply to it.
	if len(out) == 0 && (found || !other || s.unnamedForm(name, root) != nil) {
		return nil, Unnamed
	}
	for i := range out {
		if out[i].Region == e.Region {
			out[i].Region = ""
		}
	}
	return out, Mapped
}

// Known says why a call that a rule has does not name its object, or "" when
// it should: the reason of an Unnamed that is expected, for the form of the
// call that the event has. form spells that form, and is "" for any other.
// For a call that is NotMapped, why is what the call writes that no rule
// covers.
func (r *Registry) Known(e trail.Event) (why, form string) {
	s := r.services[e.Source]
	if s == nil {
		return "", ""
	}
	name := s.call(e.Name)
	if f := s.unnamedForm(name, s.root(e)); f != nil {
		return f.Why, f.String()
	}
	return s.notMapped[name], ""
}

// unnamedForm is the form of the call's Unnamed that the event has, or nil.
func (s *Service) unnamedForm(name string, root map[string]any) *Form {
	for i, f := range s.Unnamed[name] {
		found, _ := at(root, f.At)
		if slices.ContainsFunc(found, f.has) {
			return &s.Unnamed[name][i]
		}
	}
	return nil
}

// root is what the paths of a call's rules start in.
func (s *Service) root(e trail.Event) map[string]any {
	return map[string]any{
		"request":    s.body(e, e.Request, "Request"),
		"response":   s.body(e, e.Response, "Response"),
		"resources":  e.Resources.Value(),
		"additional": e.Additional.Value(),
		"account":    e.Account,
	}
}

// build answers the objects that a rule reads in a call, of which only a part
// is named if the rule takes them along with what the call names. applies is
// false when the call is of a kind that the rule does not cover, and found
// when the call has what the rule looks for.
func (r *Rule) build(root map[string]any, partial bool) (out []Object, applies, found bool) {
	if !r.applies(root) {
		return nil, false, false
	}
	if partial {
		// A value of another kind names nothing, and not every object that
		// has the other attributes.
		for _, from := range r.Identity {
			if found, _ := values(root, from); len(found) == 0 && given(root, from) {
				return nil, true, true
			}
		}
		for _, a := range product(root, r.Identity, r.Defaults) {
			if len(a) > 0 {
				out = append(out, Object{Type: r.Type, Attributes: a, Partial: true, Region: r.region(root)})
			}
		}
		return out, true, len(out) > 0
	}
	attrs, ok := r.read(root)
	for _, a := range attrs {
		out = append(out, Object{Type: r.Type, Attributes: a, Region: r.region(root)})
	}
	return out, true, ok
}

// region is the region that a call names for the rule's object, or "" for the
// call's own.
func (r *Rule) region(root map[string]any) string {
	if len(r.Region) == 0 {
		return ""
	}
	if found, _ := values(root, r.Region); len(found) > 0 {
		return found[0]
	}
	return ""
}

// call is the event's name as the rules have it.
func (s *Service) call(event string) string {
	if s.DatedNames {
		event = undated(event)
	}
	if recorded, ok := s.Recorded[event]; ok {
		return recorded
	}
	return event
}

// body is a request or a response, without its wrapping.
func (s *Service) body(e trail.Event, body trail.Body, suffix string) any {
	if s.Wrapped {
		if object, ok := body.Value().(map[string]any); ok {
			if inner, ok := object[e.Name+suffix]; ok {
				return inner
			}
		}
	}
	return body.Value()
}

// undated drops a date and version: UpdateFunctionCode20150331v2.
func undated(name string) string {
	s := name
	if i := strings.LastIndexByte(s, 'v'); i > 0 && digits(s[i+1:]) {
		s = s[:i]
	}
	if n := len(s) - 8; n > 0 && digits(s[n:]) {
		return s[:n]
	}
	return name
}

func digits(s string) bool { return s != "" && strings.Trim(s, "0123456789") == "" }

func (r *Rule) applies(root map[string]any) bool {
	for path, want := range r.When {
		if got, _ := at(root, path); !slices.Equal(got, []string{want}) {
			return false
		}
	}
	found, _ := values(root, r.Unless)
	return len(found) == 0
}

// read answers the identities that a call names: several if a field has several
// values. ok is false when a field that is not optional is not there. A value
// that is there in a format for another kind of object yields none.
func (r *Rule) read(root map[string]any) (out []map[string]string, ok bool) {
	for name, from := range r.Identity {
		if _, there := values(root, from); !there && !slices.Contains(r.Optional, name) && r.Defaults[name] == "" {
			return nil, false
		}
	}
	for _, a := range product(root, r.Identity, r.Defaults) {
		whole := true
		for name := range r.Identity {
			whole = whole && (a[name] != "" || slices.Contains(r.Optional, name))
		}
		if whole {
			out = append(out, a)
		}
	}
	return out, true
}

// product answers the attributes found, once for each combination of values.
// A default stands for an attribute that is not there. Attributes that are in
// the elements of one list are read element by element, so that a call that
// names two records does not also name the first one's name with the second
// one's type.
func product(root map[string]any, fields Fields, defaults map[string]string) []map[string]string {
	list := sharedList(fields)
	if list == "" {
		return combine(root, fields, defaults)
	}
	var out []map[string]string
	for _, e := range nodes(root, list) {
		if e == nil {
			continue
		}
		inner := maps.Clone(root)
		inner[element] = e
		within := Fields{}
		for name, from := range fields {
			for _, f := range from {
				if len(f.Path) >= len(list) && strings.EqualFold(f.Path[:len(list)], list) {
					f.Path = element + f.Path[len(list):]
				}
				within[name] = append(within[name], f)
			}
		}
		out = append(out, combine(inner, within, defaults)...)
	}
	return out
}

// element is where product puts the element of a list that it reads.
const element = "\x00element"

// sharedList is the list, as a path that ends in [], that two or more
// attributes are read from, or "" if they are not all from one. Letter case
// does not matter, as it does not in a path.
func sharedList(fields Fields) string {
	list, names := "", 0
	for _, from := range fields {
		counted := false
		for _, f := range from {
			i := strings.Index(f.Path, "[]")
			if i < 0 {
				continue
			}
			switch prefix := f.Path[:i+2]; {
			case list == "":
				list = prefix
			case !strings.EqualFold(list, prefix):
				return ""
			}
			if !counted {
				names, counted = names+1, true
			}
		}
	}
	if names < 2 {
		return ""
	}
	return list
}

func combine(root map[string]any, fields Fields, defaults map[string]string) []map[string]string {
	out := []map[string]string{{}}
	for name, from := range fields {
		// A default stands when the call leaves the attribute out: when no
		// place has anything, but a place whose format may lack it, as ECS's
		// service by its name or by the older form of its ARN lacks the
		// cluster.
		found, _ := values(root, from)
		if len(found) == 0 && defaults[name] != "" && !given(root, from) {
			found = []string{defaults[name]}
		}
		if len(found) == 0 {
			continue
		}
		var next []map[string]string
		for _, a := range out {
			for _, v := range found {
				b := maps.Clone(a)
				b[name] = v
				next = append(next, b)
			}
		}
		out = next
	}
	return out
}

// Covered answers "" for a type that has a rule, and otherwise why it has none.
func (r *Registry) Covered(typ string) string {
	if r.types[typ] != nil {
		return ""
	}
	if why := r.without[typ]; why != "" {
		return "no rule for " + typ + ": " + why
	}
	return "no rule for " + typ
}

// Partial reports whether some call takes a type's objects along, so that
// Resolve may answer only a part of their identity.
func (r *Registry) Partial(typ string) bool { return r.takenBy[typ] }

// Global reports whether a type's calls are recorded in the partition's global
// region.
func (r *Registry) Global(typ string) bool { return r.types[typ] != nil && r.types[typ].Global }

// RecordedIn answers the region where a partition records the calls that
// write a type, if its service says, and "" otherwise.
func (r *Registry) RecordedIn(typ, partition string) string {
	if s := r.types[typ]; s != nil {
		return s.RecordedIn[partition]
	}
	return ""
}

// Identity reads the attributes of an identity in the form in which Resolve
// answers them. Attributes that are null or empty are left out.
func (r *Registry) Identity(typ string, attributes map[string]any) map[string]string {
	out := map[string]string{}
	if s := r.types[typ]; s != nil && s.Identities[typ] != nil {
		for name, from := range s.Identities[typ] {
			if found, _ := values(attributes, from); len(found) > 0 {
				out[name] = found[0]
			}
		}
		return out
	}
	for name, v := range attributes {
		if s := scalar(v); s != "" {
			out[name] = s
		}
	}
	return out
}
