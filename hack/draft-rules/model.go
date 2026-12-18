package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// model is what a draft takes from one AWS service's Smithy model
// (github.com/aws/api-models-aws).
type model struct {
	SDKID         string
	ArnNamespace  string
	EventSource   string
	SigningName   string
	Protocol      string // ec2Query, awsQuery, awsJson1_0, awsJson1_1, restJson1, restXml
	GlobalHint    bool   // an endpoint rule names a URL without a region for the aws partition
	SourceGuessed bool   // the model names no event source: it is the signing name
	Operations    map[string]bool
	shapes        map[string]shape
	opInput       map[string]string
	opOutput      map[string]string
	namespacePref string
}

type shape struct {
	Type    string            `json:"type"`
	Members map[string]member `json:"members"`
	Member  *member           `json:"member"`
	Traits  map[string]json.RawMessage
	Input   *struct{ Target string } `json:"input"`
	Output  *struct{ Target string } `json:"output"`

	Operations                              []struct{ Target string } `json:"operations"`
	CollectionOperations                    []struct{ Target string } `json:"collectionOperations"`
	Resources                               []struct{ Target string } `json:"resources"`
	Create, Put, Read, Update, Delete, List *struct{ Target string }
}

type member struct {
	Target string                     `json:"target"`
	Traits map[string]json.RawMessage `json:"traits"`
}

// models finds the model of each SDK package: the directory's name without
// hyphens is the name of the Go SDK's package, as in cloudwatch-logs and
// cloudwatchlogs.
func modelDirs(root string) (map[string]string, error) {
	entries, err := os.ReadDir(filepath.Join(root, "models"))
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, e := range entries {
		if e.IsDir() {
			out[strings.ReplaceAll(e.Name(), "-", "")] = filepath.Join(root, "models", e.Name())
		}
	}
	return out, nil
}

func loadModel(dir string) (*model, error) {
	files, _ := filepath.Glob(filepath.Join(dir, "service", "*", "*.json"))
	if len(files) == 0 {
		return nil, fmt.Errorf("%s: no model", dir)
	}
	sort.Strings(files)
	b, err := os.ReadFile(files[len(files)-1])
	if err != nil {
		return nil, err
	}
	var doc struct{ Shapes map[string]shape }
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", files[len(files)-1], err)
	}
	m := &model{shapes: doc.Shapes, Operations: map[string]bool{}, opInput: map[string]string{}, opOutput: map[string]string{}}
	for id, s := range doc.Shapes {
		if s.Type != "service" {
			continue
		}
		m.namespacePref = id[:strings.IndexByte(id, '#')+1]
		var api struct {
			SDKID                 string `json:"sdkId"`
			ArnNamespace          string `json:"arnNamespace"`
			CloudTrailEventSource string `json:"cloudTrailEventSource"`
			EndpointPrefix        string `json:"endpointPrefix"`
		}
		_ = json.Unmarshal(s.Traits["aws.api#service"], &api)
		m.SDKID, m.ArnNamespace, m.EventSource = api.SDKID, api.ArnNamespace, api.CloudTrailEventSource
		if m.EventSource == "" {
			m.EventSource = api.EndpointPrefix + ".amazonaws.com"
		}
		var sigv4 struct{ Name string }
		_ = json.Unmarshal(s.Traits["aws.auth#sigv4"], &sigv4)
		m.SigningName = sigv4.Name
		// Some models carry a placeholder, as CLOUDTRAILPLACEHOLDERREPLACEDBYCDK.
		if !strings.HasSuffix(m.EventSource, ".amazonaws.com") || m.EventSource == ".amazonaws.com" {
			m.EventSource, m.SourceGuessed = "", true
			if prefix := cmp.Or(m.SigningName, m.ArnNamespace); prefix != "" {
				m.EventSource = prefix + ".amazonaws.com"
			}
		}
		for _, p := range []string{"ec2Query", "awsQuery", "restXml", "restJson1", "awsJson1_1", "awsJson1_0"} {
			if _, ok := s.Traits["aws.protocols#"+p]; ok {
				m.Protocol = p
				break
			}
		}
		if rules := string(s.Traits["smithy.rules#endpointRuleSet"]); rules != "" {
			m.GlobalHint = globalEndpoint(rules, api.EndpointPrefix)
		}
		m.walk(id, map[string]bool{})
	}
	return m, nil
}

// globalEndpoint: the rules give the aws partition one endpoint, with no region
// in it, as https://iam.amazonaws.com.
func globalEndpoint(rules, prefix string) bool {
	return prefix != "" && strings.Contains(rules, `"https://`+prefix+`.amazonaws.com"`)
}

func (m *model) walk(id string, seen map[string]bool) {
	if seen[id] {
		return
	}
	seen[id] = true
	s := m.shapes[id]
	if s.Type == "operation" {
		name := id[strings.IndexByte(id, '#')+1:]
		m.Operations[name] = true
		if s.Input != nil {
			m.opInput[name] = s.Input.Target
		}
		if s.Output != nil {
			m.opOutput[name] = s.Output.Target
		}
		return
	}
	var targets []string
	for _, list := range [][]struct{ Target string }{s.Operations, s.CollectionOperations, s.Resources} {
		for _, t := range list {
			targets = append(targets, t.Target)
		}
	}
	for _, t := range []*struct{ Target string }{s.Create, s.Put, s.Read, s.Update, s.Delete, s.List} {
		if t != nil {
			targets = append(targets, t.Target)
		}
	}
	for _, t := range targets {
		m.walk(t, seen)
	}
}

// path spells Go field names, from an operation's input or output, as
// CloudTrail's members. ok is false when the model has no such member.
func (m *model) path(op string, response bool, fields []string) (string, bool) {
	id := m.opInput[op]
	if response {
		id = m.opOutput[op]
	}
	var out []string
	for _, f := range fields {
		s, ok := m.shapes[id]
		if !ok {
			return "", false
		}
		name, mem, found := "", member{}, false
		for n, x := range s.Members {
			if strings.EqualFold(n, f) {
				name, mem, found = n, x, true
				break
			}
		}
		if !found {
			return "", false
		}
		spelled := lowerFirst(name)
		if m.Protocol == "ec2Query" {
			if q := m.traitString(mem.Traits, "aws.protocols#ec2QueryName"); q != "" {
				spelled = lowerFirst(q)
			} else if x := m.traitString(mem.Traits, "smithy.api#xmlName"); x != "" {
				spelled = lowerFirst(x)
			}
		}
		target := m.shapes[mem.Target]
		if target.Type == "list" || target.Type == "set" {
			if m.Protocol == "ec2Query" && response {
				spelled += ".item" // EC2's XML: each element is an item
			}
			spelled += "[]"
			if target.Member != nil {
				id = target.Member.Target
			}
		} else {
			id = mem.Target
		}
		out = append(out, spelled)
	}
	return strings.Join(out, "."), true
}

// member answers a member of an operation's input or output by Go field name,
// or "" if there is none.
func (m *model) member(op string, response bool, field string) string {
	id := m.opInput[op]
	if response {
		id = m.opOutput[op]
	}
	for n := range m.shapes[id].Members {
		if strings.EqualFold(n, field) {
			return n
		}
	}
	return ""
}

func (m *model) traitString(traits map[string]json.RawMessage, name string) string {
	var s string
	if raw, ok := traits[name]; ok {
		_ = json.Unmarshal(raw, &s)
	}
	return s
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

// ec2ListForms are the two ways in which EC2 records a list of strings at the
// top of a request: the older calls as instancesSet.items[].instanceId, the
// newer as wrapped XML, InstanceId[].content. Nil when the field is not such
// a list.
func (m *model) ec2ListForms(op, field string) []string {
	if m.Protocol != "ec2Query" || strings.Contains(field, ".") {
		return nil
	}
	for n, x := range m.shapes[m.opInput[op]].Members {
		if !strings.EqualFold(n, field) {
			continue
		}
		target := m.shapes[x.Target]
		if (target.Type != "list" && target.Type != "set") || target.Member == nil || m.shapes[target.Member.Target].Type != "string" {
			return nil
		}
		element := m.traitString(x.Traits, "aws.protocols#ec2QueryName")
		if element == "" {
			element = m.traitString(x.Traits, "smithy.api#xmlName")
		}
		if element == "" {
			return nil
		}
		set := lowerFirst(strings.TrimSuffix(element, "Id")) + "sSet"
		return []string{set + ".items[]." + lowerFirst(element), element + "[].content"}
	}
	return nil
}

// takesARN says whether the documentation of a top-level member of an
// operation's input mentions an ARN: the call then often takes a name or an
// ARN, which needs a format.
func (m *model) takesARN(op, field string) bool {
	if strings.Contains(field, ".") {
		return false
	}
	for n, x := range m.shapes[m.opInput[op]].Members {
		if strings.EqualFold(n, field) {
			doc := m.traitString(x.Traits, "smithy.api#documentation") + m.traitString(m.shapes[x.Target].Traits, "smithy.api#documentation")
			return nameOrARN.MatchString(stripTags.ReplaceAllString(doc, ""))
		}
	}
	return false
}

var (
	stripTags = regexp.MustCompile(`<[^>]*>`)
	// "the name or ARN", "the key ID or key ARN", "an ARN or a name": the
	// member takes either.
	nameOrARN = regexp.MustCompile(`(?i)\b(name|ID|identifier)\b[^.]{0,40}\bor\b[^.]{0,30}(\bARN\b|Amazon Resource Name)|(\bARN\b|Amazon Resource Name)[^.]{0,40}\bor\b[^.]{0,30}\b(name|ID|identifier)\b`)
)
