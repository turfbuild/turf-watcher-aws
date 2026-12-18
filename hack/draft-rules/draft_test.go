package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/turfbuild/turf-watcher-aws/watcher/service"
)

// testdata holds a made-up service, widget: a provider package, its API model
// and its service reference.
func TestDraft(t *testing.T) {
	drafts, _, err := draftAll(config{provider: "testdata/provider", models: "testdata/models", repo: "testdata/repo", packages: "widget"})
	if err != nil {
		t.Fatal(err)
	}
	if len(drafts) != 1 {
		t.Fatalf("%d drafts", len(drafts))
	}
	d := drafts[0]
	if d.Name != "widget" || d.Service.Source != "widget.amazonaws.com" || d.Service.Global {
		t.Errorf("drafted %s for %s, global %v", d.Name, d.Service.Source, d.Service.Global)
	}
	var got []string
	for _, r := range d.Service.Rules {
		got = append(got, fmt.Sprintf("%s %v %v", r.Type, r.Identity, r.Calls))
	}
	want := []string{
		// From the request: a name that the configuration gives.
		"aws_widget_gadget map[name:[{request.gadgetName }]] [CreateGadget UpdateGadget]",
		// The API takes a name or an ARN: a format to choose.
		"aws_widget_gadget map[name:[{request.gadgetName TODO}]] [DeleteGadget]",
		// @Tags names the ARN, and the identity is the name.
		"aws_widget_gadget map[name:[{request.resourceArn TODO}]] [TagResource UntagResource]",
		// From the response: an ID that AWS assigns.
		"aws_widget_sprocket map[id:[{response.sprocket.sprocketId }]] [CreateSprocket]",
		// Through a helper of the package.
		"aws_widget_sprocket map[id:[{request.sprocketId }]] [DeleteSprocket]",
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("rules\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	wantLists := map[string][]string{
		"aws_widget_doohickey has no identity":                    {"PutDoohickey"},
		"TODO: no drafted rule writes it; map it, or say why not": {"Frobnicate"},
	}
	if fmt.Sprint(d.Service.NotMapped) != fmt.Sprint(wantLists) {
		t.Errorf("not mapped %v, want %v", d.Service.NotMapped, wantLists)
	}

	src, err := d.source("v9.9.9")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"var widget = Service{", `Identity: Fields{"name": {{"request.gadgetName", ""}}},`} {
		if !strings.Contains(string(src), line) {
			t.Errorf("the source has no line %s:\n%s", line, src)
		}
	}
	test, err := d.test()
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"CreateSprocket", ` + "`null`, `" + `{"sprocket":{"sprocketId":"id-1"}}` + "`" + `, "widget_sprocket id=id-1"},`; !strings.Contains(string(test), want) {
		t.Errorf("the test has no case %s:\n%s", want, test)
	}
}

// The watcher's tests reject a draft that is left as it is.
func TestDraftIsMarked(t *testing.T) {
	drafts, _, err := draftAll(config{provider: "testdata/provider", models: "testdata/models", repo: "testdata/repo", packages: "widget"})
	if err != nil {
		t.Fatal(err)
	}
	marked := slices.ContainsFunc(drafts[0].Service.Rules, func(r service.Rule) bool { return hasTODO(r) })
	if !marked {
		t.Error("no rule has a TODO")
	}
}

func TestEC2ListForms(t *testing.T) {
	m := &model{Protocol: "ec2Query", opInput: map[string]string{"TerminateInstances": "in"}, shapes: map[string]shape{
		"in":     {Type: "structure", Members: map[string]member{"InstanceIds": {Target: "list", Traits: raw(`{"smithy.api#xmlName":"InstanceId"}`)}}},
		"list":   {Type: "list", Member: &member{Target: "string"}},
		"string": {Type: "string"},
	}}
	got := m.ec2ListForms("TerminateInstances", "InstanceIds")
	if want := []string{"instancesSet.items[].instanceId", "InstanceId[].content"}; !slices.Equal(got, want) {
		t.Errorf("%v, want %v", got, want)
	}
}

func raw(s string) map[string]json.RawMessage {
	var out map[string]json.RawMessage
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		panic(err)
	}
	return out
}
