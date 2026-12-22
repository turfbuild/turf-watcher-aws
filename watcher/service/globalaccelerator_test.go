package service

import "testing"

// The calls of a capture that created, changed and destroyed one object of
// each kind, with the Terraform provider and by hand.
func TestGlobalAcceleratorEvents(t *testing.T) {
	testEvents(t, globalaccelerator, map[string]string{
		"CreateAccelerator":            "globalaccelerator_accelerator arn=arn:aws:globalaccelerator::111122223333:accelerator/11111111-2222-4333-8444-000000000114",
		"CreateCrossAccountAttachment": "globalaccelerator_cross_account_attachment arn=arn:aws:globalaccelerator::111122223333:attachment/11111111-2222-4333-8444-000000000126",
		"CreateEndpointGroup":          "globalaccelerator_endpoint_group arn=arn:aws:globalaccelerator::111122223333:accelerator/11111111-2222-4333-8444-000000000114/listener/abcdef01/endpoint-group/abcdef012345",
		"CreateListener":               "globalaccelerator_listener arn=arn:aws:globalaccelerator::111122223333:accelerator/11111111-2222-4333-8444-000000000114/listener/abcdef01",
		"DeleteAccelerator":            "globalaccelerator_accelerator arn=arn:aws:globalaccelerator::111122223333:accelerator/11111111-2222-4333-8444-000000000114",
		"DeleteCrossAccountAttachment": "globalaccelerator_cross_account_attachment arn=arn:aws:globalaccelerator::111122223333:attachment/11111111-2222-4333-8444-000000000126",
		"DeleteEndpointGroup":          "globalaccelerator_endpoint_group arn=arn:aws:globalaccelerator::111122223333:accelerator/11111111-2222-4333-8444-000000000114/listener/abcdef01/endpoint-group/abcdef012345",
		"DeleteListener":               "globalaccelerator_listener arn=arn:aws:globalaccelerator::111122223333:accelerator/11111111-2222-4333-8444-000000000114/listener/abcdef01",
		"TagResource":                  "globalaccelerator_cross_account_attachment arn=arn:aws:globalaccelerator::111122223333:attachment/11111111-2222-4333-8444-000000000126",
		"UntagResource": lines(
			"globalaccelerator_accelerator arn=arn:aws:globalaccelerator::111122223333:accelerator/11111111-2222-4333-8444-000000000114",
			"globalaccelerator_custom_routing_accelerator arn=arn:aws:globalaccelerator::111122223333:accelerator/11111111-2222-4333-8444-000000000114",
		),
		"UpdateAccelerator":            "globalaccelerator_accelerator arn=arn:aws:globalaccelerator::111122223333:accelerator/11111111-2222-4333-8444-000000000114",
		"UpdateCrossAccountAttachment": "globalaccelerator_cross_account_attachment arn=arn:aws:globalaccelerator::111122223333:attachment/11111111-2222-4333-8444-000000000126",
		"UpdateEndpointGroup":          "globalaccelerator_endpoint_group arn=arn:aws:globalaccelerator::111122223333:accelerator/11111111-2222-4333-8444-000000000114/listener/abcdef01/endpoint-group/abcdef012345",
		"UpdateListener":               "globalaccelerator_listener arn=arn:aws:globalaccelerator::111122223333:accelerator/11111111-2222-4333-8444-000000000114/listener/abcdef01",
	})
}

func TestGlobalAcceleratorModel(t *testing.T) {
	const (
		arn         = "arn:aws:globalaccelerator::111122223333:"
		accelerator = arn + "accelerator/0b1c2d3e-4f50-6172-8394-a5b6c7d8e9f0"
		listener    = accelerator + "/listener/abcde123"
		group       = listener + "/endpoint-group/fghij456"
		attachment  = arn + "attachment/0b1c2d3e-4f50-6172-8394-a5b6c7d8e9f1"
	)
	both := lines("globalaccelerator_accelerator arn="+accelerator, "globalaccelerator_custom_routing_accelerator arn="+accelerator)
	testModelled(t, globalaccelerator, []modelled{
		// Recorded, as AWS's documentation has it.
		{"CreateAccelerator", `{"name":"cloudTrailTest"}`, `{"accelerator":{"acceleratorArn":"` + accelerator + `","name":"cloudTrailTest"}}`,
			"globalaccelerator_accelerator arn=" + accelerator},
		{"CreateListener", `{"acceleratorArn":"` + accelerator + `","portRanges":[{"fromPort":80,"toPort":80}],"protocol":"TCP"}`,
			`{"listener":{"listenerArn":"` + listener + `"}}`, "globalaccelerator_listener arn=" + listener},
		{"UpdateListener", `{"listenerArn":"` + listener + `","portRanges":[]}`, "", "globalaccelerator_listener arn=" + listener},
		{"DeleteListener", `{"listenerArn":"` + listener + `"}`, "", "globalaccelerator_listener arn=" + listener},
		// The rest after the model.
		{"UpdateAccelerator", `{"acceleratorArn":"` + accelerator + `","enabled":false}`, "", "globalaccelerator_accelerator arn=" + accelerator},
		{"UpdateAcceleratorAttributes", `{"acceleratorArn":"` + accelerator + `","flowLogsEnabled":true}`, "", both},
		{"TagResource", `{"resourceArn":"` + accelerator + `","tags":[{"key":"a","value":"b"}]}`, "", both},
		{"UntagResource", `{"resourceArn":"` + attachment + `","tagKeys":["a"]}`, "", "globalaccelerator_cross_account_attachment arn=" + attachment},
		{"TagResource", `{"resourceArn":"` + listener + `"}`, "", "unnamed"},
		{"CreateEndpointGroup", `{"listenerArn":"` + listener + `","endpointGroupRegion":"us-east-1"}`,
			`{"endpointGroup":{"endpointGroupArn":"` + group + `"}}`, "globalaccelerator_endpoint_group arn=" + group},
		{"AddEndpoints", `{"endpointGroupArn":"` + group + `","endpointConfigurations":[{"endpointId":"eipalloc-1"}]}`, "", "globalaccelerator_endpoint_group arn=" + group},
		{"RemoveCustomRoutingEndpoints", `{"endpointGroupArn":"` + group + `","endpointIds":["subnet-1"]}`, "",
			"globalaccelerator_custom_routing_endpoint_group arn=" + group},
		{"CreateCrossAccountAttachment", `{"name":"share"}`, `{"crossAccountAttachment":{"attachmentArn":"` + attachment + `"}}`,
			"globalaccelerator_cross_account_attachment arn=" + attachment},
		{"ProvisionByoipCidr", `{"cidr":"192.0.2.0/24"}`, "", "not_mapped"},
	})
}

// The service's calls are recorded in us-west-2, in the aws partition, and
// it is not global.
func TestGlobalAcceleratorIsRecordedInUSWest2(t *testing.T) {
	const typ = "aws_globalaccelerator_accelerator"
	if Default.Global(typ) {
		t.Error("global")
	}
	for partition, want := range map[string]string{"aws": "us-west-2", "aws-us-gov": "", "aws-cn": ""} {
		if got := Default.RecordedIn(typ, partition); got != want {
			t.Errorf("%s: %q, want %q", partition, got, want)
		}
	}
}
