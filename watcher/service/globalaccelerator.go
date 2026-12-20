package service

// Global Accelerator names everything by its ARN, which has no region:
// accelerator/id for both kinds of accelerator, with listener/id and then
// endpoint-group/id after it for what an accelerator has, and attachment/id
// for a cross-account attachment. An accelerator cannot be deleted while it
// has listeners, nor a listener while it has endpoint groups.
//
// The service's API is in us-west-2 alone, and CloudTrail records its calls
// there, so an object's region is that one whatever its ARN says. That is so
// in the aws partition, the one that has Global Accelerator; in any other an
// object has no region, and is uncovered.
var globalaccelerator = Service{
	Source:     "globalaccelerator.amazonaws.com",
	RecordedIn: map[string]string{"aws": "us-west-2"},

	Rules: []Rule{
		{
			Type:     "aws_globalaccelerator_accelerator",
			Identity: Fields{"arn": {{"response.accelerator.acceleratorArn", ""}}},
			Calls:    []string{"CreateAccelerator"},
			Seen:     []string{"CreateAccelerator"},
		},
		{
			Type:     "aws_globalaccelerator_accelerator",
			Identity: Fields{"arn": {{"request.acceleratorArn", ""}}},
			Calls:    []string{"DeleteAccelerator", "UpdateAccelerator", "UpdateAcceleratorAttributes"},
			Seen:     []string{"DeleteAccelerator", "UpdateAccelerator"},
		},
		{
			Type:     "aws_globalaccelerator_accelerator",
			Identity: Fields{"arn": {{"request.resourceArn", GlobalAcceleratorARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"UntagResource"},
		},
		{
			Type:     "aws_globalaccelerator_cross_account_attachment",
			Identity: Fields{"arn": {{"response.crossAccountAttachment.attachmentArn", ""}}},
			Calls:    []string{"CreateCrossAccountAttachment"},
			Seen:     []string{"CreateCrossAccountAttachment"},
		},
		{
			Type:     "aws_globalaccelerator_cross_account_attachment",
			Identity: Fields{"arn": {{"request.attachmentArn", ""}}},
			Calls:    []string{"DeleteCrossAccountAttachment", "UpdateCrossAccountAttachment"},
			Seen:     []string{"DeleteCrossAccountAttachment", "UpdateCrossAccountAttachment"},
		},
		{
			Type:     "aws_globalaccelerator_cross_account_attachment",
			Identity: Fields{"arn": {{"request.resourceArn", GlobalAcceleratorAttachmentARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"TagResource"},
		},
		{
			// The provider sets a custom routing accelerator's flow logs
			// with UpdateAcceleratorAttributes.
			Type:     "aws_globalaccelerator_custom_routing_accelerator",
			Identity: Fields{"arn": {{"response.accelerator.acceleratorArn", ""}}},
			Calls:    []string{"CreateCustomRoutingAccelerator"},
		},
		{
			Type:     "aws_globalaccelerator_custom_routing_accelerator",
			Identity: Fields{"arn": {{"request.acceleratorArn", ""}}},
			Calls: []string{
				"DeleteCustomRoutingAccelerator", "UpdateAcceleratorAttributes", "UpdateCustomRoutingAccelerator",
				"UpdateCustomRoutingAcceleratorAttributes",
			},
		},
		{
			Type:     "aws_globalaccelerator_custom_routing_accelerator",
			Identity: Fields{"arn": {{"request.resourceArn", GlobalAcceleratorARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"UntagResource"},
		},
		{
			Type:     "aws_globalaccelerator_custom_routing_endpoint_group",
			Identity: Fields{"arn": {{"response.endpointGroup.endpointGroupArn", ""}}},
			Calls:    []string{"CreateCustomRoutingEndpointGroup"},
		},
		{
			Type:     "aws_globalaccelerator_custom_routing_endpoint_group",
			Identity: Fields{"arn": {{"request.endpointGroupArn", ""}}},
			Calls: []string{
				"AddCustomRoutingEndpoints", "AllowCustomRoutingTraffic", "DeleteCustomRoutingEndpointGroup",
				"DenyCustomRoutingTraffic", "RemoveCustomRoutingEndpoints",
			},
		},
		{
			Type:     "aws_globalaccelerator_custom_routing_listener",
			Identity: Fields{"arn": {{"response.listener.listenerArn", ""}}},
			Calls:    []string{"CreateCustomRoutingListener"},
		},
		{
			Type:     "aws_globalaccelerator_custom_routing_listener",
			Identity: Fields{"arn": {{"request.listenerArn", ""}}},
			Calls:    []string{"DeleteCustomRoutingListener", "UpdateCustomRoutingListener"},
		},
		{
			Type:     "aws_globalaccelerator_endpoint_group",
			Identity: Fields{"arn": {{"response.endpointGroup.endpointGroupArn", ""}}},
			Calls:    []string{"CreateEndpointGroup"},
			Seen:     []string{"CreateEndpointGroup"},
		},
		{
			Type:     "aws_globalaccelerator_endpoint_group",
			Identity: Fields{"arn": {{"request.endpointGroupArn", ""}}},
			Calls:    []string{"AddEndpoints", "DeleteEndpointGroup", "RemoveEndpoints", "UpdateEndpointGroup"},
			Seen:     []string{"DeleteEndpointGroup", "UpdateEndpointGroup"},
		},
		{
			Type:     "aws_globalaccelerator_listener",
			Identity: Fields{"arn": {{"response.listener.listenerArn", ""}}},
			Calls:    []string{"CreateListener"},
			Seen:     []string{"CreateListener"},
		},
		{
			Type:     "aws_globalaccelerator_listener",
			Identity: Fields{"arn": {{"request.listenerArn", ""}}},
			Calls:    []string{"DeleteListener", "UpdateListener"},
			Seen:     []string{"DeleteListener", "UpdateListener"},
		},
	},

	NotMapped: map[string][]string{
		"no resource type manages an address range of your own": {
			"AdvertiseByoipCidr", "DeprovisionByoipCidr", "ProvisionByoipCidr", "WithdrawByoipCidr",
		},
	},
}
