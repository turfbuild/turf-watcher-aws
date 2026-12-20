package main

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/turfbuild/turf-watcher-aws/watcher/service"
)

// todo is the mark of what a reviewer must decide. The watcher's tests
// reject it, so that a draft cannot land as it is.
const todo = "TODO"

// draft is one AWS service's rules, as drafted.
type draft struct {
	Name    string // the variable and the file
	Service service.Service
	Model   *model
	Notes   []string // for the reviewer, at the top of the file
}

// awsService is what a draft knows of one AWS service.
type awsService struct {
	model    *model
	writes   map[string]bool
	inferred bool // no copy of the service reference: writes are guessed from names
	draft    *draft
	hints    []bool
}

func newAWSService(m *model, reference []string) *awsService {
	a := &awsService{model: m, writes: map[string]bool{}}
	if reference == nil {
		a.inferred = true
		for op := range m.Operations {
			if !readOnlyName(op) {
				a.writes[op] = true
			}
		}
	}
	for _, op := range reference {
		a.writes[op] = true
	}
	short := strings.TrimSuffix(m.EventSource, ".amazonaws.com")
	a.draft = &draft{Name: goName(short), Model: m, Service: service.Service{Source: m.EventSource}}
	if m.SourceGuessed {
		a.draft.note("the API model names no CloudTrail event source; " + m.EventSource + " is its signing name. Check it against a real event.")
	}
	if m.Protocol == "ec2Query" {
		a.draft.Service.Wrapped = true
		a.draft.note("EC2's query calls are recorded in two ways: the older with names of their own and lists in items " +
			"(instancesSet.items[].instanceId), the newer as wrapped XML (FlowLogId[].content). The paths here are the model's; check each.")
	}
	if a.inferred {
		a.draft.note(fmt.Sprintf("there is no copy of the service reference for %s: run hack/service-reference.sh %s. "+
			"The calls here are the model's that do not read, by their names.", short, short))
	}
	return a
}

func readOnlyName(op string) bool {
	for _, p := range []string{"Get", "List", "Describe", "BatchGet", "Search", "Query", "Scan", "Head", "Lookup", "Preview", "Validate", "Test", "Simulate", "Estimate"} {
		if strings.HasPrefix(op, p) {
			return true
		}
	}
	return false
}

func goName(s string) string {
	return strings.NewReplacer("-", "", ".", "", "_", "").Replace(s)
}

func (d *draft) note(s string) {
	if !slices.Contains(d.Notes, s) {
		d.Notes = append(d.Notes, s)
	}
}

// traps are what is known of a service's events that no model says: a
// warning, never a guess.
var traps = map[string][]string{
	"s3.amazonaws.com": {"S3 records the bucket of a call as bucketName, which the API calls Bucket: check each path that the model spells bucket."},
	"secretsmanager.amazonaws.com": {"a secret's ARN ends in a random suffix, and calls take the name or the ARN: a rule that compares an ARN " +
		"needs a format that drops the suffix, or reads the name."},
	"events.amazonaws.com": {"EventBridge leaves out the bus when it is the default one: a rule that reads eventBusName must make it optional, " +
		"and the identity's spelling of the default bus must agree."},
	"globalaccelerator.amazonaws.com": {"Global Accelerator is said to record its calls in us-west-2: check the region of a real event before Global is set."},
	"lambda.amazonaws.com":            {"Lambda adds a date to the names of its events (UpdateFunctionCode20150331v2): set DatedNames."},
	"apigatewayv2.amazonaws.com": {"API Gateway records the calls of both its APIs as apigateway.amazonaws.com, whatever this model says: " +
		"merge this draft into that service, and tell the two apart by the fields that they name (apiId, restApiId)."},
	"elasticloadbalancing.amazonaws.com": {"both APIs of Elastic Load Balancing have calls of one name (CreateLoadBalancer, AddTags): " +
		"merge the two drafts, and tell them apart by the fields that they name (loadBalancerName, loadBalancerArn)."},
	"applicationautoscaling.amazonaws.com": {"CloudTrail records Application Auto Scaling's calls as autoscaling.amazonaws.com, " +
		"with application-autoscaling in additionalEventData, whatever this model says: merge this draft into that service, and tell " +
		"the two apart by the fields that they name (serviceNamespace, autoScalingGroupName)."},
	"glue.amazonaws.com": {"Glue keeps the names of databases and tables in lower case, and a call that leaves out catalogId means " +
		"the caller's account, which no rule can say."},
	"monitoring.amazonaws.com": {"the IAM prefix cloudwatch has the calls of CloudWatch's other APIs, which this model does not: " +
		"list them as not this API's."},
}

// identityAttrs are the attributes a rule reads: all but account_id and region.
func identityAttrs(all []string) []string {
	var out []string
	for _, a := range all {
		if a != "account_id" && a != "region" {
			out = append(out, a)
		}
	}
	return out
}

func arnish(a string) bool { return a == "arn" || strings.HasSuffix(a, "_arn") }

// idAttr is the attribute of the identity that the resource's ID is, or "".
func idAttr(r *resource, attrs []string) string {
	// Create sets the ID to an attribute: d.SetId(name).
	if src := r.Set[""]; src.Kind == "attr" && slices.Contains(attrs, src.Attr) {
		return src.Attr
	}
	switch {
	case r.IDIsArn && slices.Contains(attrs, r.ArnIdentity):
		return r.ArnIdentity
	case len(attrs) == 1 && r.IDFormat == "":
		return attrs[0]
	case slices.Contains(attrs, "id"):
		return "id"
	}
	return ""
}

type ruleKey struct{ typ, fields, optional string }

// add drafts the rules of one resource type whose calls go to this service.
// It answers the calls in which it found no attribute of the identity.
func (a *awsService) add(p *pkg, r *resource, identity []string, calls []call) (unresolved []string) {
	attrs := identityAttrs(identity)
	id := idAttr(r, attrs)
	a.hints = append(a.hints, r.Global)
	byKey := map[ruleKey]*service.Rule{}
	var order []ruleKey
	for _, c := range calls {
		if !a.writes[c.Op] {
			continue
		}
		fields := service.Fields{}
		found := 0
		for _, attr := range attrs {
			from, ok := a.find(p, r, c, attr, id, attrs)
			if ok {
				found++
			} else {
				from = []service.From{{Path: todo}}
			}
			fields[attr] = from
		}
		if found == 0 && len(attrs) > 0 {
			unresolved = append(unresolved, c.Op)
			continue
		}
		rule := service.Rule{Type: r.Type, Identity: fields}
		for _, o := range r.Optional {
			if fields[o] != nil && fields[o][0].Path != todo {
				rule.Optional = append(rule.Optional, o)
			}
		}
		k := keyOf(rule)
		if byKey[k] == nil {
			byKey[k] = &rule
			order = append(order, k)
		}
		if !slices.Contains(byKey[k].Calls, c.Op) {
			byKey[k].Calls = append(byKey[k].Calls, c.Op)
		}
	}
	for _, k := range order {
		sort.Strings(byKey[k].Calls)
		a.draft.Service.Rules = append(a.draft.Service.Rules, *byKey[k])
	}
	a.dropPartial(r.Type)
	return unresolved
}

// dropPartial takes a call out of a rule with a TODO when another rule for
// the type reads the whole identity from it.
func (a *awsService) dropPartial(typ string) {
	whole := map[string]bool{}
	for _, r := range a.draft.Service.Rules {
		if r.Type == typ && !hasTODO(r) {
			for _, c := range r.Calls {
				whole[c] = true
			}
		}
	}
	var out []service.Rule
	for _, r := range a.draft.Service.Rules {
		if r.Type == typ && hasTODO(r) {
			r.Calls = slices.DeleteFunc(r.Calls, func(c string) bool { return whole[c] })
			if len(r.Calls) == 0 {
				continue
			}
		}
		out = append(out, r)
	}
	a.draft.Service.Rules = out
}

func hasTODO(r service.Rule) bool {
	for _, from := range r.Identity {
		for _, f := range from {
			if strings.Contains(f.Path, todo) || strings.Contains(string(f.Format), todo) {
				return true
			}
		}
	}
	return false
}

func keyOf(r service.Rule) ruleKey {
	var parts []string
	for _, name := range slices.Sorted(maps.Keys(r.Identity)) {
		for _, f := range r.Identity[name] {
			parts = append(parts, name+"="+strings.ToLower(f.Path)+"|"+string(f.Format))
		}
	}
	return ruleKey{r.Type, strings.Join(parts, ","), strings.Join(r.Optional, ",")}
}

// find answers where a call names one attribute of the identity.
func (a *awsService) find(p *pkg, r *resource, c call, attr, id string, attrs []string) ([]service.From, bool) {
	m := a.model
	var plain, viaARN, named []string
	for _, field := range slices.Sorted(maps.Keys(c.Fields)) {
		src := c.Fields[field]
		if c.Phase == "create" && src.Kind == "id" {
			continue // there is no ID yet
		}
		if _, ok := m.path(c.Op, false, strings.Split(field, ".")); !ok {
			a.draft.note(fmt.Sprintf("%s: the provider sets %s, which the model does not have; the draft does not read it.", c.Op, field))
			continue
		}
		switch {
		case src.Kind == "attr" && src.Attr == attr, (src.Kind == "id" || src.Kind == "attr" && src.Attr == "id") && id == attr:
			plain = append(plain, field)
		case len(attrs) == 1 && !arnish(attr) && src.Kind == "attr" && src.Attr == "arn":
			viaARN = append(viaARN, field)
		case (src.Kind == "" || src.Kind == "id" && id == "") && sameName(field, attr):
			// A part of an ID that the provider parses into a variable,
			// as clusterName, nodeGroupName := parse(d.Id()): the field
			// whose name is the attribute's.
			named = append(named, field)
		}
	}
	if len(plain) == 0 {
		plain = named
	}
	// AutoFlex: the model's field, with the prefix or without, is the input's.
	modelType := c.Model
	if modelType == "" {
		modelType = r.Model
	}
	if c.Expanded && modelType != "" {
		for _, f := range p.modelFields(modelType) {
			if f.Tag != attr {
				continue
			}
			for _, name := range []string{c.Prefix + f.Go, f.Go} {
				if member := m.member(c.Op, false, name); member != "" && !slices.Contains(plain, member) {
					plain = append(plain, member)
					break
				}
			}
		}
	}
	var out []service.From
	for _, field := range plain {
		if forms := m.ec2ListForms(c.Op, field); forms != nil {
			for _, f := range forms {
				out = append(out, service.From{Path: "request." + f})
			}
			continue
		}
		from := service.From{Path: a.spell(c.Op, false, field)}
		if !arnish(attr) && m.takesARN(c.Op, field) {
			from.Format = todo // a name or an ARN, says the API reference
		}
		out = append(out, from)
	}
	if len(out) == 0 {
		for _, field := range viaARN {
			out = append(out, service.From{Path: a.spell(c.Op, false, field), Format: todo})
		}
	}
	// A create whose object AWS names: the response has it.
	if c.Phase == "create" {
		for _, key := range []string{attr, ""} {
			if key == "" && id != attr {
				continue
			}
			src, ok := r.Set[key]
			if !ok || src.Kind != "response" || src.Op != c.Op || len(src.Path) == 0 {
				continue
			}
			if path, ok := m.path(c.Op, true, src.Path); ok {
				from := []service.From{{Path: "response." + path}}
				// EC2 lists its elements as items in some responses, and as
				// item in others.
				if strings.Contains(path, ".item[]") {
					from = append(from, service.From{Path: "response." + strings.ReplaceAll(path, ".item[]", ".items[]")})
				}
				if len(out) == 0 || out[0].Format == todo {
					out = from
				}
				break
			}
		}
	}
	return out, len(out) > 0
}

// spell turns a Go field path of an input into the path that CloudTrail has,
// as far as the model says.
func (a *awsService) spell(op string, response bool, field string) string {
	root := "request."
	if response {
		root = "response."
	}
	if path, ok := a.model.path(op, response, strings.Split(field, ".")); ok {
		return root + path
	}
	a.draft.note(fmt.Sprintf("%s: the model has no member %s; the path is the provider's spelling.", op, field))
	var parts []string
	for _, p := range strings.Split(field, ".") {
		parts = append(parts, lowerFirst(p))
	}
	return root + strings.Join(parts, ".")
}

// finish lists the calls that no rule has, and the types that got none.
// accounted are calls that the service's existing rules already have or
// list: a draft of new types leaves them out.
func (a *awsService) finish(identityTypes []string, noIdentity, unresolved map[string][]string, accounted map[string]bool) {
	s := &a.draft.Service
	inRule := maps.Clone(accounted)
	if inRule == nil {
		inRule = map[string]bool{}
	}
	ruled := map[string]bool{}
	for _, r := range s.Rules {
		ruled[r.Type] = true
		for _, c := range r.Calls {
			inRule[c] = true
		}
	}
	listed := map[string]bool{}
	s.NotMapped = map[string][]string{}
	add := func(why, op string) {
		s.NotMapped[why] = append(s.NotMapped[why], op)
		listed[op] = true
	}
	for _, typ := range slices.Sorted(maps.Keys(unresolved)) {
		for _, op := range unresolved[typ] {
			if !inRule[op] && !listed[op] {
				add("TODO: "+typ+" calls it, and the draft found no field for its identity", op)
			}
		}
	}
	for _, typ := range slices.Sorted(maps.Keys(noIdentity)) {
		for _, op := range noIdentity[typ] {
			if a.writes[op] && !inRule[op] && !listed[op] {
				add(typ+" has no identity", op)
			}
		}
	}
	for _, op := range slices.Sorted(maps.Keys(a.writes)) {
		if !inRule[op] && !listed[op] {
			add("TODO: no drafted rule writes it; map it, or say why not", op)
		}
	}
	for why := range s.NotMapped {
		sort.Strings(s.NotMapped[why])
	}
	for _, typ := range identityTypes {
		if !ruled[typ] {
			if s.Without == nil {
				s.Without = map[string]string{}
			}
			s.Without[typ] = "TODO: the draft found no call that names it"
		}
	}
	for _, t := range traps[s.Source] {
		a.draft.note(t)
	}
}

// global says whether the service's identities name no region, as a global
// service's do, and notes where the model or the provider disagrees.
func (a *awsService) global(identities map[string][]string) {
	region, without := 0, 0
	for _, r := range a.draft.Service.Rules {
		attrs := identities[r.Type]
		// An identity without an account is an ARN or a URL, which says
		// where it is: SQS's queue_url, Secrets Manager's secret_id.
		switch {
		case slices.Contains(attrs, "region"):
			region++
		case slices.Contains(attrs, "account_id"):
			without++
		}
	}
	a.draft.Service.Global = without > 0 && region == 0
	hinted := a.model.GlobalHint || slices.Contains(a.hints, true)
	if region+without > 0 && hinted != a.draft.Service.Global {
		a.draft.note(fmt.Sprintf("the identities say Global is %v, and the model's endpoints or the provider's @Region say %v: check it.",
			a.draft.Service.Global, hinted))
	}
}

// sameName says whether an input's field, NodegroupName, and an attribute,
// node_group_name, have one name but for case and underscores.
func sameName(field, attr string) bool {
	if i := strings.LastIndexByte(field, '.'); i >= 0 {
		field = field[i+1:]
	}
	return strings.EqualFold(field, strings.ReplaceAll(attr, "_", ""))
}
