package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/format"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/turfbuild/turf-watcher-aws/watcher/service"
	"github.com/turfbuild/turf-watcher-aws/watcher/trail"
)

// source writes a draft as a service file in the style of the others.
func (d *draft) source(provider string) ([]byte, error) {
	var b bytes.Buffer
	s := d.Service
	fmt.Fprintf(&b, "package service\n\n")
	fmt.Fprintf(&b, "// Drafted by hack/draft-rules from terraform-provider-aws %s and AWS's API models.\n", provider)
	fmt.Fprintf(&b, "// Its rules are drawn from the model and seen in no event. Resolve every TODO,\n")
	fmt.Fprintf(&b, "// then rewrite this comment to say what is true of the service. Add it to All and\n")
	fmt.Fprintf(&b, "// to hack/service-reference.sh, and take its types out of unmapped_test.go.\n")
	for _, n := range d.Notes {
		fmt.Fprintf(&b, "//\n// TODO: %s\n", n)
	}
	fmt.Fprintf(&b, "var %s = Service{\n", d.Name)
	fmt.Fprintf(&b, "Source: %q,\n", s.Source)
	if s.Global {
		fmt.Fprintf(&b, "Global: true,\n")
	}
	if s.Wrapped {
		fmt.Fprintf(&b, "Wrapped: true,\n")
	}
	fmt.Fprintf(&b, "\nRules: []Rule{\n")
	for _, r := range s.Rules {
		fmt.Fprintf(&b, "{\nType: %q,\n", r.Type)
		fmt.Fprintf(&b, "Identity: %s,\n", fields(r.Identity))
		if len(r.Optional) > 0 {
			fmt.Fprintf(&b, "Optional: %s,\n", list(r.Optional))
		}
		fmt.Fprintf(&b, "Calls: %s,\n},\n", list(r.Calls))
	}
	fmt.Fprintf(&b, "},\n")
	if len(s.Without) > 0 {
		fmt.Fprintf(&b, "\nWithout: map[string]string{\n")
		for _, typ := range slices.Sorted(maps.Keys(s.Without)) {
			fmt.Fprintf(&b, "%q: %q,\n", typ, s.Without[typ])
		}
		fmt.Fprintf(&b, "},\n")
	}
	if len(s.NotMapped) > 0 {
		if len(s.Without) == 0 {
			fmt.Fprintf(&b, "\n")
		}
		fmt.Fprintf(&b, "NotMapped: map[string][]string{\n")
		for _, why := range slices.Sorted(maps.Keys(s.NotMapped)) {
			fmt.Fprintf(&b, "%q: %s,\n", why, strings.TrimPrefix(list(s.NotMapped[why]), "[]string"))
		}
		fmt.Fprintf(&b, "},\n")
	}
	fmt.Fprintf(&b, "}\n")
	return format.Source(b.Bytes())
}

func fields(f service.Fields) string {
	var parts []string
	for _, name := range slices.Sorted(maps.Keys(f)) {
		var from []string
		for _, x := range f[name] {
			from = append(from, fmt.Sprintf("{%q, %q}", x.Path, string(x.Format)))
		}
		parts = append(parts, fmt.Sprintf("%q: {%s}", name, strings.Join(from, ", ")))
	}
	if len(parts) > 1 {
		return "Fields{\n" + strings.Join(parts, ",\n") + ",\n}"
	}
	return "Fields{" + strings.Join(parts, "") + "}"
}

// list is a []string literal, wrapped as the hand-written files are.
func list(items []string) string {
	var quoted []string
	for _, s := range items {
		quoted = append(quoted, strconv.Quote(s))
	}
	one := "[]string{" + strings.Join(quoted, ", ") + "}"
	if len(one) <= 100 {
		return one
	}
	var b strings.Builder
	b.WriteString("[]string{\n")
	line := ""
	for _, q := range quoted {
		if line != "" && len(line)+len(q) > 110 {
			b.WriteString(line + "\n")
			line = ""
		}
		line += q + ", "
	}
	b.WriteString(line + "\n}")
	return b.String()
}

// test writes a test of the draft: for each rule with no TODO, a synthetic
// event of its first call, built from the model's spelling of its paths.
func (d *draft) test() ([]byte, error) {
	clean := d.Service
	clean.Rules = slices.DeleteFunc(slices.Clone(clean.Rules), hasTODO)
	registry := service.New([]service.Service{clean})
	var b bytes.Buffer
	fmt.Fprintf(&b, "package service\n\nimport \"testing\"\n\n")
	fmt.Fprintf(&b, "// TODO: the cases are drawn from the model and agree with the draft by\n")
	fmt.Fprintf(&b, "// construction. Check each against the API reference, and add a real event when\n")
	fmt.Fprintf(&b, "// there is one.\n")
	title := strings.ToUpper(d.Name[:1]) + d.Name[1:]
	if len(d.Name) <= 3 {
		title = strings.ToUpper(d.Name) // KMS, IAM, EC2
	}
	fmt.Fprintf(&b, "func Test%sModel(t *testing.T) {\n", title)
	fmt.Fprintf(&b, "testModelled(t, %s, []modelled{\n", d.Name)
	done := map[string]bool{}
	for _, r := range clean.Rules {
		if len(r.Calls) == 0 {
			continue
		}
		op := r.Calls[0]
		request, response := map[string]any{}, map[string]any{}
		for _, name := range slices.Sorted(maps.Keys(r.Identity)) {
			f := r.Identity[name][0]
			root, path, _ := strings.Cut(f.Path, ".")
			target := request
			if root == "response" {
				target = response
			}
			put(target, strings.Split(path, "."), sample(d.Model, name))
		}
		req, resp := encode(request), encode(response)
		key := op + req + resp
		if done[key] {
			continue
		}
		done[key] = true
		record := fmt.Sprintf(`{"eventID":"e","eventTime":"2026-11-20T07:07:17Z","eventSource":%q,"eventName":%q,
			"awsRegion":"us-west-2","recipientAccountId":"111122223333","requestParameters":%s,"responseElements":%s}`,
			clean.Source, op, orNull(req), orNull(resp))
		e, err := trail.Decode(record)
		if err != nil {
			return nil, err
		}
		want := render(registry.Resolve(e))
		fmt.Fprintf(&b, "{%q, `%s`, `%s`, %q},\n", op, orNull(req), resp, want)
	}
	fmt.Fprintf(&b, "})\n}\n")
	return format.Source(b.Bytes())
}

func sample(m *model, attr string) string {
	if arnish(attr) {
		return "arn:aws:" + m.ArnNamespace + ":us-west-2:111122223333:example/" + strings.ReplaceAll(attr, "_", "-") + "-1"
	}
	return strings.ReplaceAll(attr, "_", "-") + "-1"
}

// put sets a value at a path, with a list of one for a step that takes each
// element.
func put(object map[string]any, path []string, v string) {
	step, each := strings.CutSuffix(path[0], "[]")
	if len(path) == 1 {
		if each {
			object[step] = []any{v}
		} else {
			object[step] = v
		}
		return
	}
	inner, _ := object[step].(map[string]any)
	if list, ok := object[step].([]any); ok && len(list) == 1 {
		inner, _ = list[0].(map[string]any)
	}
	if inner == nil {
		inner = map[string]any{}
		if each {
			object[step] = []any{inner}
		} else {
			object[step] = inner
		}
	}
	put(inner, path[1:], v)
}

func encode(v map[string]any) string {
	if len(v) == 0 {
		return ""
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func orNull(s string) string {
	if s == "" {
		return "null"
	}
	return s
}

// render spells objects as the watcher's tests do.
func render(found []service.Object, outcome service.Outcome) string {
	if outcome != service.Mapped {
		return string(outcome)
	}
	var out []string
	for _, o := range found {
		s := strings.TrimPrefix(o.Type, "aws_")
		if o.Partial {
			s = "+" + s
		}
		for _, name := range slices.Sorted(maps.Keys(o.Attributes)) {
			s += " " + name + "=" + o.Attributes[name]
		}
		out = append(out, s)
	}
	slices.Sort(out)
	return strings.Join(out, "\n")
}
