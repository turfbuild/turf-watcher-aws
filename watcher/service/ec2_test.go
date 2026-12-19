package service

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestEC2Events(t *testing.T) {
	const (
		vpc    = "vpc-226e1b41de7df40b0"
		group  = "sg-4ff0eb7fda479b4cc"
		table  = "rtb-0ff8c324f2bc53c9a"
		subnet = "subnet-3a0d4c27979115d4a"
		igw    = "internet_gateway id=igw-55fdd550e12e61604"
	)
	// What comes and goes with a VPC. The events at hand are of the same one.
	with := lines(
		"default_security_group id=sg-0e7b4c4624bb7c69b", "security_group id=sg-0e7b4c4624bb7c69b",
		"network_acl id=acl-7b017eefa57ab2aaf", "route_table id=rtb-e4b54844d1d4ec77e",
	)
	groups := func(more ...string) string {
		return lines(append(more, "default_security_group id="+group, "security_group id="+group)...)
	}
	testEvents(t, ec2, map[string]string{
		"RunInstances":                 "instance id=i-f2df71b1931872dc5",
		"TerminateInstances":           lines("instance id=i-f2df71b1931872dc5", "+volume_attachment instance_id=i-f2df71b1931872dc5"),
		"ImportKeyPair":                "key_pair key_name=example-hosts",
		"DeleteKeyPair":                "key_pair key_name=example-hosts",
		"CreateVpc":                    "vpc id=" + vpc,
		"ModifyVpcAttribute":           lines("default_vpc id="+vpc, "vpc id="+vpc),
		"DeleteVpc":                    lines("default_vpc id="+vpc, "vpc id="+vpc, "+vpc_security_group_vpc_association vpc_id="+vpc),
		"CreateVpcResourceCreation":    with,
		"DeleteVpcResourceDeletion":    with,
		"CreateSubnet":                 "subnet id=" + subnet,
		"ModifySubnetAttribute":        "subnet id=" + subnet,
		"DeleteSubnet":                 "subnet id=" + subnet,
		"CreateInternetGateway":        igw,
		"AttachInternetGateway":        igw,
		"DetachInternetGateway":        igw,
		"DeleteInternetGateway":        igw,
		"CreateRouteTable":             "route_table id=" + table,
		"CreateRoute":                  lines("route destination_cidr_block=0.0.0.0/0 route_table_id="+table, "route_table id="+table),
		"DeleteRouteTable":             lines("route_table id="+table, "+route route_table_id="+table, "+vpc_endpoint_route_table_association route_table_id="+table),
		"AssociateRouteTable":          "route_table_association id=rtbassoc-4b2b7ee0437a3ec79",
		"DisassociateRouteTable":       "route_table_association id=rtbassoc-4b2b7ee0437a3ec79",
		"DeleteNetworkInterface":       "network_interface id=eni-b09b2a7da0dfeec19",
		"SharedSnapshotVolumeCreated":  "ignored",
		"DetachInternetGateway failed": "internet_gateway id=igw-b9d3af3993d85c4d6",
		"AuthorizeSecurityGroupEgress": groups("vpc_security_group_egress_rule id=sgr-4aa0b82c13e6495b5"),
		"AuthorizeSecurityGroupIngress": groups(
			"vpc_security_group_ingress_rule id=sgr-417689c798431202d",
			"vpc_security_group_ingress_rule id=sgr-034e8974748ffafb4",
			"vpc_security_group_ingress_rule id=sgr-895d536cc9f4a8b25",
		),
		"RevokeSecurityGroupEgress": groups("vpc_security_group_egress_rule id=sgr-4b72efba0f140e386"),
		// The group's rules are named only in a response.
		"RevokeSecurityGroupEgress failed": groups(),
		"CreateSecurityGroup":              "security_group id=" + group,
		"DeleteSecurityGroup":              lines("security_group id="+group, "+vpc_security_group_vpc_association security_group_id="+group),
	})
}

func TestEC2Model(t *testing.T) {
	groups := func(id string, more ...string) string {
		return lines(append(more, "default_security_group id="+id, "security_group id="+id)...)
	}
	testModelled(t, ec2, []modelled{
		// What EC2 records when an attachment of a network interface completes,
		// as for those that ELB and EKS attach.
		{"NetworkInterfaceAttachmentCompleted", "", "", "ignored"},
		// The older form.
		{"StopInstances", `{"instancesSet":{"items":[{"instanceId":"i-1"},{"instanceId":"i-2"}]},"force":false}`, "", lines("instance id=i-1", "instance id=i-2")},
		{"ModifyInstanceAttribute", `{"instanceId":"i-1","instanceType":{"value":"t3.large"}}`, "", "instance id=i-1"},
		{"RebootInstances", `{"instancesSet":{"items":[{"instanceId":"i-1"}]}}`, "", "ignored"},
		{"AttachVolume", `{"volumeId":"vol-1","instanceId":"i-1","device":"/dev/sdf","deleteOnTermination":false}`, "", lines("instance id=i-1", "volume_attachment device_name=/dev/sdf instance_id=i-1 volume_id=vol-1")},
		{"DetachVolume", `{"volumeId":"vol-1","force":false}`, `{"volumeId":"vol-1","instanceId":"i-1","device":"/dev/sdf","status":"detaching"}`, lines("instance id=i-1", "volume_attachment device_name=/dev/sdf instance_id=i-1 volume_id=vol-1")},
		{"CreateVolume", `{"size":"80","zone":"us-west-2a"}`, `{"volumeId":"vol-1"}`, lines("ebs_volume id=vol-1", "ebs_volume_copy id=vol-1")},
		{"AllocateAddress", `{"domain":"vpc"}`, `{"allocationId":"eipalloc-1"}`, "eip id=eipalloc-1"},
		{"AssociateAddress", `{"allocationId":"eipalloc-1","instanceId":"i-1"}`, `{"associationId":"eipassoc-1"}`, lines("eip id=eipalloc-1", "instance id=i-1")},
		{"AssociateAddress", `{"allocationId":"eipalloc-1","networkInterfaceId":"eni-1"}`, `{"associationId":"eipassoc-1"}`, "eip id=eipalloc-1"},
		{"DisassociateAddress", `{"associationId":"eipassoc-1"}`, "", "not_mapped"},
		{"CreateNetworkAclEntry", `{"networkAclId":"acl-1","ruleNumber":100,"egress":false,"aclProtocol":"6"}`, "", lines("network_acl id=acl-1", "network_acl_rule egress=false network_acl_id=acl-1 rule_number=100")},
		{"DeleteNetworkAclEntry", `{"networkAclId":"acl-1","ruleNumber":100,"egress":true}`, "", lines("network_acl id=acl-1", "network_acl_rule egress=true network_acl_id=acl-1 rule_number=100")},
		{"DeleteNetworkAcl", `{"networkAclId":"acl-1"}`, "", lines("network_acl id=acl-1", "+network_acl_rule network_acl_id=acl-1")},
		// EC2 keeps a range in its canonical form, whatever the call had.
		{"CreateRoute", `{"routeTableId":"rtb-1","destinationCidrBlock":"100.68.0.18/18"}`, "", lines("route destination_cidr_block=100.68.0.0/18 route_table_id=rtb-1", "route_table id=rtb-1")},
		{"DeleteRoute", `{"routeTableId":"rtb-1","destinationIpv6CidrBlock":"0::0/0"}`, "", lines("route destination_ipv6_cidr_block=::/0 route_table_id=rtb-1", "route_table id=rtb-1")},
		{"ReplaceRoute", `{"routeTableId":"rtb-1","destinationPrefixListId":"pl-1"}`, "", lines("route destination_prefix_list_id=pl-1 route_table_id=rtb-1", "route_table id=rtb-1")},
		{"ReplaceRouteTableAssociation", `{"routeTableId":"rtb-2","associationId":"rtbassoc-1"}`, `{"newAssociationId":"rtbassoc-2"}`, lines("route_table_association id=rtbassoc-1", "route_table_association id=rtbassoc-2")},
		{"ModifyImageAttribute", `{"imageId":"ami-1","attributeType":"launchPermission","launchPermission":{"add":{"items":[{"userId":"444455556666"},{"group":"all"}]},"remove":{"items":[{"organizationArn":"arn:aws:organizations::111122223333:organization/o-1"}]}}}`, "", lines(
			"ami_launch_permission image_id=ami-1 launch_permission_account_id=444455556666",
			"ami_launch_permission group=all image_id=ami-1",
			"ami_launch_permission image_id=ami-1 organization_arn=arn:aws:organizations::111122223333:organization/o-1",
		)},
		{"DeregisterImage", `{"imageId":"ami-1","deleteAssociatedSnapshots":false}`, "", "+ami_launch_permission image_id=ami-1"},

		// The newer form: wrapped XML, in which a list of one is its element.
		{"CreateFlowLogs", `{"CreateFlowLogsRequest":{"ResourceId":{"tag":1,"content":"vpc-1"},"ResourceType":"VPC"}}`, `{"CreateFlowLogsResponse":{"unsuccessful":"","flowLogIdSet":{"item":"fl-1"}}}`, "flow_log id=fl-1"},
		{"CreateFlowLogs", `{"CreateFlowLogsRequest":{}}`, `{"CreateFlowLogsResponse":{"flowLogIdSet":{"item":["fl-1","fl-2"]}}}`, lines("flow_log id=fl-1", "flow_log id=fl-2")},
		{"DeleteFlowLogs", `{"DeleteFlowLogsRequest":{"FlowLogId":{"tag":1,"content":"fl-1"}}}`, "", "flow_log id=fl-1"},
		{"DeleteFlowLogs", `{"DeleteFlowLogsRequest":{"FlowLogId":[{"tag":1,"content":"fl-1"},{"tag":2,"content":"fl-2"}]}}`, "", lines("flow_log id=fl-1", "flow_log id=fl-2")},
		{"CreateNatGateway", `{"CreateNatGatewayRequest":{"SubnetId":"subnet-1","AllocationId":"eipalloc-1"}}`, `{"CreateNatGatewayResponse":{"natGateway":{"natGatewayId":"nat-1","subnetId":"subnet-1"}}}`, "nat_gateway id=nat-1"},
		{"DeleteNatGateway", `{"DeleteNatGatewayRequest":{"NatGatewayId":"nat-1"}}`, "", "nat_gateway id=nat-1"},
		{"CreateLaunchTemplate", `{"CreateLaunchTemplateRequest":{"LaunchTemplateName":"web"}}`, `{"CreateLaunchTemplateResponse":{"launchTemplate":{"launchTemplateId":"lt-1","launchTemplateName":"web"}}}`, "launch_template id=lt-1"},
		{"DeleteLaunchTemplate", `{"DeleteLaunchTemplateRequest":{"LaunchTemplateName":"web"}}`, `{"DeleteLaunchTemplateResponse":{"launchTemplate":{"launchTemplateId":"lt-1"}}}`, "launch_template id=lt-1"},
		{"DeleteLaunchTemplateVersions", `{"DeleteLaunchTemplateVersionsRequest":{"LaunchTemplateName":"web"}}`, `{"DeleteLaunchTemplateVersionsResponse":{"successfullyDeletedLaunchTemplateVersionSet":{"item":{"launchTemplateId":"lt-1","versionNumber":2}}}}`, "launch_template id=lt-1"},
		{"ReplaceIamInstanceProfileAssociation", `{"ReplaceIamInstanceProfileAssociationRequest":{"AssociationId":"iip-assoc-1"}}`, `{"ReplaceIamInstanceProfileAssociationResponse":{"iamInstanceProfileAssociation":{"associationId":"iip-assoc-2","instanceId":"i-1"}}}`, "instance id=i-1"},
		{"ModifyInstanceCreditSpecification", `{"ModifyInstanceCreditSpecificationRequest":{"InstanceCreditSpecification":{"tag":1,"InstanceId":"i-1","CpuCredits":"standard"}}}`, "", "instance id=i-1"},
		{"CreateVpcEndpoint", `{"CreateVpcEndpointRequest":{"RouteTableId":{"tag":1,"content":"rtb-1"},"VpcId":"vpc-1"}}`, `{"CreateVpcEndpointResponse":{"vpcEndpoint":{"vpcEndpointId":"vpce-1"}}}`, lines("vpc_endpoint id=vpce-1", "vpc_endpoint_route_table_association route_table_id=rtb-1 vpc_endpoint_id=vpce-1")},
		{"ModifyVpcEndpoint", `{"ModifyVpcEndpointRequest":{"VpcEndpointId":"vpce-1","PolicyDocument":"{}"}}`, "", "vpc_endpoint id=vpce-1"},
		{"ModifyVpcEndpoint", `{"ModifyVpcEndpointRequest":{"VpcEndpointId":"vpce-1","AddRouteTableId":{"tag":1,"content":"rtb-2"},"RemoveRouteTableId":{"tag":1,"content":"rtb-1"}}}`, "", lines(
			"vpc_endpoint id=vpce-1",
			"vpc_endpoint_route_table_association route_table_id=rtb-1 vpc_endpoint_id=vpce-1",
			"vpc_endpoint_route_table_association route_table_id=rtb-2 vpc_endpoint_id=vpce-1",
		)},
		{"DeleteVpcEndpoints", `{"DeleteVpcEndpointsRequest":{"VpcEndpointId":{"tag":1,"content":"vpce-1"}}}`, "", lines("vpc_endpoint id=vpce-1", "+vpc_endpoint_route_table_association vpc_endpoint_id=vpce-1")},
		{"EnableSerialConsoleAccess", `{"EnableSerialConsoleAccessRequest":""}`, `{"EnableSerialConsoleAccessResponse":{"serialConsoleAccessEnabled":true}}`, "ec2_serial_console_access"},
		{"EnableEbsEncryptionByDefault", `{"EnableEbsEncryptionByDefaultRequest":""}`, "", "ebs_encryption_by_default"},
		{"CreateDefaultVpc", `{"CreateDefaultVpcRequest":""}`, `{"CreateDefaultVpcResponse":{"vpc":{"vpcId":"vpc-1","isDefault":true}}}`, lines("default_vpc id=vpc-1", "vpc id=vpc-1")},
		{"DisassociateVpcCidrBlock", `{"DisassociateVpcCidrBlockRequest":{"AssociationId":"vpc-cidr-assoc-1"}}`, `{"DisassociateVpcCidrBlockResponse":{"vpcId":"vpc-1"}}`, lines("default_vpc id=vpc-1", "vpc id=vpc-1")},
		{"CreateTransitGatewayRoute", `{"CreateTransitGatewayRouteRequest":{"TransitGatewayRouteTableId":"tgw-rtb-1","DestinationCidrBlock":"10.0.0.1/8"}}`, "", "ec2_transit_gateway_route destination_cidr_block=10.0.0.0/8 transit_gateway_route_table_id=tgw-rtb-1"},
		{"DeleteTransitGatewayRouteTable", `{"DeleteTransitGatewayRouteTableRequest":{"TransitGatewayRouteTableId":"tgw-rtb-1"}}`, "", lines("+ec2_transit_gateway_route transit_gateway_route_table_id=tgw-rtb-1", "+ec2_transit_gateway_route_table_propagation transit_gateway_route_table_id=tgw-rtb-1")},
		{"EnableTransitGatewayRouteTablePropagation", `{"EnableTransitGatewayRouteTablePropagationRequest":{"TransitGatewayRouteTableId":"tgw-rtb-1","TransitGatewayAttachmentId":"tgw-attach-1"}}`, "", "ec2_transit_gateway_route_table_propagation transit_gateway_attachment_id=tgw-attach-1 transit_gateway_route_table_id=tgw-rtb-1"},

		// Security groups, and the rules that are resources of their own.
		{"RevokeSecurityGroupIngress", `{"groupId":"sg-1","securityGroupRuleIds":{"items":[{"securityGroupRuleId":"sgr-1"}]}}`, `{"_return":true}`, groups("sg-1", "vpc_security_group_ingress_rule id=sgr-1")},
		{"AuthorizeSecurityGroupIngress", `{"groupName":"default"}`, `{"_return":true,"securityGroupRuleSet":{"items":[{"groupId":"sg-1","securityGroupRuleId":"sgr-1"}]}}`, groups("sg-1", "vpc_security_group_ingress_rule id=sgr-1")},
		{"ModifySecurityGroupRules", `{"ModifySecurityGroupRulesRequest":{"GroupId":"sg-1","SecurityGroupRule":{"tag":1,"SecurityGroupRuleId":"sgr-1","SecurityGroupRule":{"IpProtocol":"tcp"}}}}`, "", groups("sg-1", "vpc_security_group_egress_rule id=sgr-1", "vpc_security_group_ingress_rule id=sgr-1")},
		{"AssociateSecurityGroupVpc", `{"AssociateSecurityGroupVpcRequest":{"GroupId":"sg-1","VpcId":"vpc-1"}}`, "", "vpc_security_group_vpc_association security_group_id=sg-1 vpc_id=vpc-1"},
	})
}

// Tags go by ID alone, for objects of any type. The index then has the ID for
// the type that it is of.
func TestEC2Tags(t *testing.T) {
	found, outcome := Default.Resolve(event(t, `{"eventID":"e","eventTime":"2026-11-20T07:07:17Z","eventSource":"ec2.amazonaws.com","eventName":"CreateTags",
		"requestParameters":{"resourcesSet":{"items":[{"resourceId":"i-1"},{"resourceId":"vpc-1"}]},"tagSet":{"items":[{"key":"a","value":"b"}]}}}`))
	got := map[string]bool{}
	for _, o := range found {
		if len(o.Attributes) != 1 || o.Partial {
			t.Errorf("%+v", o)
		}
		for _, id := range o.Attributes {
			got[o.Type+" "+id] = true
		}
	}
	if outcome != Mapped || !got["aws_instance i-1"] || !got["aws_vpc vpc-1"] || !got["aws_ec2_transit_gateway_metering_policy vpc-1"] {
		t.Errorf("%s: %v", outcome, got)
	}
}

// testdata/ec2-refused.json has calls with made-up IDs, made as dry runs and
// refused. Nothing was written, but CloudTrail records the request of such a
// call in the form that it always has. Every rule finds in it what it looks for
// in a request.
func TestEC2RecordedRequests(t *testing.T) {
	// What these calls leave to the response, or say in one of several ways.
	elsewhere := map[string]bool{
		"DetachVolume aws_instance":                      true,
		"DetachVolume aws_volume_attachment":             true,
		"ModifyImageAttribute aws_ami_launch_permission": true,
	}
	var records []json.RawMessage
	readJSON(t, "testdata/ec2-refused.json", &records)
	if len(records) < 80 {
		t.Fatalf("%d records", len(records))
	}
	for _, raw := range records {
		e := event(t, string(raw))
		if _, outcome := Default.Resolve(e); outcome != Mapped && e.Name != "DetachVolume" {
			t.Errorf("%s: %s", e.Name, outcome)
		}
		root := map[string]any{"request": ec2.body(e, e.Request, "Request")}
		rules := 0
		for _, r := range ec2.Rules {
			if !slices.Contains(slices.Concat(r.Calls, r.GoesWith), e.Name) {
				continue
			}
			rules++
			for name, from := range r.Identity {
				asks := slices.ContainsFunc(from, func(f From) bool { return strings.HasPrefix(f.Path, "request.") })
				if found, _ := values(root, from); asks && len(found) == 0 && !slices.Contains(r.Optional, name) &&
					!slices.Contains(r.GoesWith, e.Name) && !elsewhere[e.Name+" "+r.Type] {
					t.Errorf("%s: %s of %s is not in the request", e.Name, name, r.Type)
				}
			}
		}
		if rules == 0 {
			t.Errorf("%s has no rule", e.Name)
		}
	}
	if got, want := objects(t, string(records[slices.IndexFunc(records, func(r json.RawMessage) bool {
		return strings.Contains(string(r), `"eventName":"ModifyImageAttribute"`)
	})])), lines(
		"ami_launch_permission image_id=ami-0123456789abcdef0 launch_permission_account_id=111122223333",
		"ami_launch_permission image_id=ami-0123456789abcdef0 organization_arn=arn:aws:organizations::111122223333:organization/o-abcdefghij",
	); got != want {
		t.Errorf("ModifyImageAttribute wrote\n%s\nwant\n%s", got, want)
	}
}
