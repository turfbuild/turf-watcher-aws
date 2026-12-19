package service

import "slices"

// EC2 has recorded its calls in two ways. The older ones have names of their
// own and lists in items: instancesSet.items[].instanceId. The newer ones are
// wrapped XML: see Service.Wrapped.
var ec2 = Service{
	Source:  "ec2.amazonaws.com",
	Wrapped: true,
	Internal: []string{
		"CreateVpcResourceCreation", "DeleteVpcResourceDeletion", "NetworkInterfaceAttachmentCompleted", "SharedSnapshotVolumeCreated",
	},

	Rules: slices.Concat([]Rule{
		{
			Type:     "aws_instance",
			Identity: Fields{"id": {{"response.instancesSet.items[].instanceId", ""}, {"response.instanceIdSet.item[]", ""}}},
			Calls:    []string{"RunInstances", "RunScheduledInstances"},
			Seen:     []string{"RunInstances"},
		},
		{
			Type:     "aws_instance",
			Identity: Fields{"id": {{"request.instancesSet.items[].instanceId", ""}}},
			Calls:    []string{"MonitorInstances", "StartInstances", "StopInstances", "TerminateInstances", "UnmonitorInstances"},
			Seen:     []string{"TerminateInstances"},
		},
		{
			// An address is associated with an instance or with a network interface.
			Type:     "aws_instance",
			Identity: Fields{"id": {{"request.instanceId", ""}}},
			Calls: []string{
				"AssociateAddress", "AssociateIamInstanceProfile", "AttachNetworkInterface", "AttachVolume",
				"CreateReplaceRootVolumeTask", "ModifyInstanceAttribute", "ModifyInstanceCapacityReservationAttributes",
				"ModifyInstanceCpuOptions", "ModifyInstanceMaintenanceOptions", "ModifyInstanceMetadataOptions",
				"ModifyInstanceNetworkPerformanceOptions", "ModifyInstancePlacement", "ModifyPrivateDnsNameOptions",
				"ResetInstanceAttribute",
			},
		},
		{
			Type:     "aws_instance",
			Identity: Fields{"id": {{"request.instanceId", ""}, {"response.instanceId", ""}}},
			Calls:    []string{"DetachVolume"},
		},
		{
			Type:     "aws_instance",
			Identity: Fields{"id": {{"response.iamInstanceProfileAssociation.instanceId", ""}}},
			Calls:    []string{"DisassociateIamInstanceProfile", "ReplaceIamInstanceProfileAssociation"},
		},
		{
			Type:     "aws_instance",
			Identity: Fields{"id": {{"request.InstanceCreditSpecification[].instanceId", ""}}},
			Calls:    []string{"ModifyInstanceCreditSpecification"},
		},
		{
			// DeleteKeyPair also takes an ID, and then nothing in the event has the
			// name: see Unnamed.
			Type:     "aws_key_pair",
			Identity: Fields{"key_name": {{"request.keyName", ""}}},
			Calls:    []string{"CreateKeyPair", "DeleteKeyPair", "ImportKeyPair"},
			Seen:     []string{"DeleteKeyPair", "ImportKeyPair"},
		},
		{
			Type:     "aws_launch_template",
			Identity: Fields{"id": {{"response.launchTemplate.launchTemplateId", ""}}},
			Calls:    []string{"CreateLaunchTemplate"},
		},
		{
			// A template is named by its ID or by its name, and the response has the ID.
			Type:     "aws_launch_template",
			Identity: Fields{"id": {{"request.launchTemplateId", ""}, {"response.launchTemplate.launchTemplateId", ""}}},
			Calls:    []string{"DeleteLaunchTemplate", "ModifyLaunchTemplate"},
		},
		{
			Type:     "aws_launch_template",
			Identity: Fields{"id": {{"request.launchTemplateId", ""}, {"response.launchTemplateVersion.launchTemplateId", ""}}},
			Calls:    []string{"CreateLaunchTemplateVersion"},
		},
		{
			Type:     "aws_launch_template",
			Identity: Fields{"id": {{"request.launchTemplateId", ""}, {"response.successfullyDeletedLaunchTemplateVersionSet.item[].launchTemplateId", ""}}},
			Calls:    []string{"DeleteLaunchTemplateVersions"},
		},
		{
			// An image is shared with a group, an account, an organization or a unit of one,
			// and a call can add and remove several of each.
			Type: "aws_ami_launch_permission",
			Identity: Fields{
				"image_id": {{"request.imageId", ""}},
				"group":    {{"request.launchPermission.add.items[].group", ""}},
			},
			Absent: []string{"launch_permission_account_id", "organization_arn", "organizational_unit_arn"},
			Calls:  []string{"ModifyImageAttribute"},
		},
		{
			Type: "aws_ami_launch_permission",
			Identity: Fields{
				"image_id":                     {{"request.imageId", ""}},
				"launch_permission_account_id": {{"request.launchPermission.add.items[].userId", ""}},
			},
			Absent: []string{"group", "organization_arn", "organizational_unit_arn"},
			Calls:  []string{"ModifyImageAttribute"},
		},
		{
			Type: "aws_ami_launch_permission",
			Identity: Fields{
				"image_id":         {{"request.imageId", ""}},
				"organization_arn": {{"request.launchPermission.add.items[].organizationArn", ""}},
			},
			Absent: []string{"group", "launch_permission_account_id", "organizational_unit_arn"},
			Calls:  []string{"ModifyImageAttribute"},
		},
		{
			Type: "aws_ami_launch_permission",
			Identity: Fields{
				"image_id":                {{"request.imageId", ""}},
				"organizational_unit_arn": {{"request.launchPermission.add.items[].organizationalUnitArn", ""}},
			},
			Absent: []string{"group", "launch_permission_account_id", "organization_arn"},
			Calls:  []string{"ModifyImageAttribute"},
		},
		{
			Type: "aws_ami_launch_permission",
			Identity: Fields{
				"image_id": {{"request.imageId", ""}},
				"group":    {{"request.launchPermission.remove.items[].group", ""}},
			},
			Absent: []string{"launch_permission_account_id", "organization_arn", "organizational_unit_arn"},
			Calls:  []string{"ModifyImageAttribute"},
		},
		{
			Type: "aws_ami_launch_permission",
			Identity: Fields{
				"image_id":                     {{"request.imageId", ""}},
				"launch_permission_account_id": {{"request.launchPermission.remove.items[].userId", ""}},
			},
			Absent: []string{"group", "organization_arn", "organizational_unit_arn"},
			Calls:  []string{"ModifyImageAttribute"},
		},
		{
			Type: "aws_ami_launch_permission",
			Identity: Fields{
				"image_id":         {{"request.imageId", ""}},
				"organization_arn": {{"request.launchPermission.remove.items[].organizationArn", ""}},
			},
			Absent: []string{"group", "launch_permission_account_id", "organizational_unit_arn"},
			Calls:  []string{"ModifyImageAttribute"},
		},
		{
			Type: "aws_ami_launch_permission",
			Identity: Fields{
				"image_id":                {{"request.imageId", ""}},
				"organizational_unit_arn": {{"request.launchPermission.remove.items[].organizationalUnitArn", ""}},
			},
			Absent: []string{"group", "launch_permission_account_id", "organization_arn"},
			Calls:  []string{"ModifyImageAttribute"},
		},
		{
			Type:     "aws_ami_launch_permission",
			Identity: Fields{"image_id": {{"request.imageId", ""}}},
			GoesWith: []string{"DeregisterImage", "ResetImageAttribute"},
		},
		{
			Type:     "aws_ebs_volume",
			Identity: Fields{"id": {{"response.volumeId", ""}, {"response.volumeSet.item[].volumeId", ""}}},
			Calls:    []string{"CopyVolumes", "CreateVolume"},
		},
		{
			Type:     "aws_ebs_volume",
			Identity: Fields{"id": {{"request.volumeId", ""}}},
			Calls:    []string{"DeleteVolume", "ModifyVolume", "RestoreVolumeFromRecycleBin"},
		},
		{
			Type:     "aws_ebs_volume_copy",
			Identity: Fields{"id": {{"response.volumeId", ""}, {"response.volumeSet.item[].volumeId", ""}}},
			Calls:    []string{"CopyVolumes", "CreateVolume"},
		},
		{
			Type:     "aws_ebs_volume_copy",
			Identity: Fields{"id": {{"request.volumeId", ""}}},
			Calls:    []string{"DeleteVolume", "ModifyVolume", "RestoreVolumeFromRecycleBin"},
		},
		{
			// DetachVolume needs only the volume. The response has the rest.
			Type: "aws_volume_attachment",
			Identity: Fields{
				"device_name": {{"request.device", ""}, {"response.device", ""}},
				"instance_id": {{"request.instanceId", ""}, {"response.instanceId", ""}},
				"volume_id":   {{"request.volumeId", ""}},
			},
			Calls: []string{"AttachVolume", "DetachVolume"},
		},
		{
			Type:     "aws_volume_attachment",
			Identity: Fields{"instance_id": {{"request.instancesSet.items[].instanceId", ""}}},
			GoesWith: []string{"TerminateInstances"},
			Seen:     []string{"TerminateInstances"},
		},
		{
			// A region has one of each of these settings, so the call alone names it.
			Type:     "aws_ebs_encryption_by_default",
			Identity: Fields{},
			Calls:    []string{"DisableEbsEncryptionByDefault", "EnableEbsEncryptionByDefault"},
		},
		{
			Type:     "aws_ebs_snapshot_block_public_access",
			Identity: Fields{},
			Calls:    []string{"DisableSnapshotBlockPublicAccess", "EnableSnapshotBlockPublicAccess"},
		},
		{
			Type:     "aws_ec2_capacity_manager",
			Identity: Fields{},
			Calls:    []string{"DisableCapacityManager", "EnableCapacityManager", "UpdateCapacityManagerOrganizationsAccess"},
		},
		{
			Type:     "aws_ec2_image_block_public_access",
			Identity: Fields{},
			Calls:    []string{"DisableImageBlockPublicAccess", "EnableImageBlockPublicAccess"},
		},
		{
			Type:     "aws_ec2_serial_console_access",
			Identity: Fields{},
			Calls:    []string{"DisableSerialConsoleAccess", "EnableSerialConsoleAccess"},
		},
		{
			Type:     "aws_vpc",
			Identity: Fields{"id": {{"response.vpc.vpcId", ""}}},
			Calls:    []string{"CreateDefaultVpc", "CreateVpc"},
			Seen:     []string{"CreateVpc"},
		},
		{
			Type:     "aws_vpc",
			Identity: Fields{"id": {{"request.vpcId", ""}}},
			Calls:    []string{"AssociateDhcpOptions", "AssociateVpcCidrBlock", "DeleteVpc", "ModifyVpcAttribute", "ModifyVpcTenancy"},
			Seen:     []string{"DeleteVpc", "ModifyVpcAttribute"},
		},
		{
			Type:     "aws_vpc",
			Identity: Fields{"id": {{"response.vpcId", ""}}},
			Calls:    []string{"DisassociateVpcCidrBlock"},
		},
		{
			Type:     "aws_default_vpc",
			Identity: Fields{"id": {{"response.vpc.vpcId", ""}}},
			Calls:    []string{"CreateDefaultVpc"},
		},
		{
			Type:     "aws_default_vpc",
			Identity: Fields{"id": {{"request.vpcId", ""}}},
			Calls:    []string{"AssociateDhcpOptions", "AssociateVpcCidrBlock", "DeleteVpc", "ModifyVpcAttribute", "ModifyVpcTenancy"},
			Seen:     []string{"DeleteVpc", "ModifyVpcAttribute"},
		},
		{
			Type:     "aws_default_vpc",
			Identity: Fields{"id": {{"response.vpcId", ""}}},
			Calls:    []string{"DisassociateVpcCidrBlock"},
		},
		{
			Type:     "aws_vpc_encryption_control",
			Identity: Fields{"id": {{"response.vpcEncryptionControl.vpcEncryptionControlId", ""}}},
			Calls:    []string{"CreateVpcEncryptionControl"},
		},
		{
			Type:     "aws_vpc_encryption_control",
			Identity: Fields{"id": {{"request.vpcEncryptionControlId", ""}}},
			Calls:    []string{"DeleteVpcEncryptionControl", "ModifyVpcEncryptionControl"},
		},
		{
			Type:     "aws_subnet",
			Identity: Fields{"id": {{"response.subnet.subnetId", ""}}},
			Calls:    []string{"CreateDefaultSubnet", "CreateSubnet"},
			Seen:     []string{"CreateSubnet"},
		},
		{
			Type:     "aws_subnet",
			Identity: Fields{"id": {{"request.subnetId", ""}}},
			Calls:    []string{"AssociateSubnetCidrBlock", "DeleteSubnet", "ModifySubnetAttribute"},
			Seen:     []string{"DeleteSubnet", "ModifySubnetAttribute"},
		},
		{
			Type:     "aws_subnet",
			Identity: Fields{"id": {{"response.subnetId", ""}}},
			Calls:    []string{"DisassociateSubnetCidrBlock"},
		},
		{
			Type:     "aws_internet_gateway",
			Identity: Fields{"id": {{"response.internetGateway.internetGatewayId", ""}}},
			Calls:    []string{"CreateInternetGateway"},
			Seen:     []string{"CreateInternetGateway"},
		},
		{
			Type:     "aws_internet_gateway",
			Identity: Fields{"id": {{"request.internetGatewayId", ""}}},
			Calls:    []string{"AttachInternetGateway", "DeleteInternetGateway", "DetachInternetGateway"},
			Seen:     []string{"AttachInternetGateway", "DeleteInternetGateway", "DetachInternetGateway"},
		},
		{
			Type:     "aws_nat_gateway",
			Identity: Fields{"id": {{"response.natGateway.natGatewayId", ""}}},
			Calls:    []string{"CreateNatGateway"},
		},
		{
			Type:     "aws_nat_gateway",
			Identity: Fields{"id": {{"request.natGatewayId", ""}}},
			Calls: []string{
				"AssignPrivateNatGatewayAddress", "AssociateNatGatewayAddress", "AttachApplianceToNatGateway", "DeleteNatGateway",
				"DetachApplianceFromNatGateway", "DisassociateNatGatewayAddress", "UnassignPrivateNatGatewayAddress",
			},
		},
		{
			Type:     "aws_eip",
			Identity: Fields{"id": {{"response.allocationId", ""}}},
			Calls:    []string{"AllocateAddress"},
		},
		{
			Type:     "aws_eip",
			Identity: Fields{"id": {{"request.allocationId", ""}}},
			Calls:    []string{"AssociateAddress", "ModifyAddressAttribute", "ReleaseAddress", "ResetAddressAttribute"},
		},
		{
			Type:     "aws_flow_log",
			Identity: Fields{"id": {{"response.flowLogIdSet.item[]", ""}}},
			Calls:    []string{"CreateFlowLogs"},
		},
		{
			Type:     "aws_flow_log",
			Identity: Fields{"id": {{"request.FlowLogId[].content", ""}}},
			Calls:    []string{"DeleteFlowLogs"},
		},
		{
			Type:     "aws_network_interface",
			Identity: Fields{"id": {{"response.networkInterface.networkInterfaceId", ""}}},
			Calls:    []string{"CreateNetworkInterface"},
		},
		{
			// EC2 also deletes an interface by itself, with its instance. Such an event has
			// no request.
			Type:     "aws_network_interface",
			Identity: Fields{"id": {{"request.networkInterfaceId", ""}, {"resources[].ARN", NetworkInterfaceOfARN}}},
			Calls: []string{
				"AssignIpv6Addresses", "AssignPrivateIpAddresses", "AttachNetworkInterface", "DeleteNetworkInterface",
				"ModifyNetworkInterfaceAttribute", "ModifyPublicIpDnsNameOptions", "ResetNetworkInterfaceAttribute",
				"UnassignIpv6Addresses", "UnassignPrivateIpAddresses",
			},
			Seen: []string{"DeleteNetworkInterface"},
		},
		{
			Type:     "aws_route_table",
			Identity: Fields{"id": {{"response.routeTable.routeTableId", ""}}},
			Calls:    []string{"CreateRouteTable"},
			Seen:     []string{"CreateRouteTable"},
		},
		{
			Type:     "aws_route_table",
			Identity: Fields{"id": {{"request.routeTableId", ""}}},
			Calls: []string{
				"CreateRoute", "DeleteRoute", "DeleteRouteTable", "DisableVgwRoutePropagation", "EnableVgwRoutePropagation",
				"ReplaceRoute",
			},
			Seen: []string{"CreateRoute", "DeleteRouteTable"},
		},
		{
			// A VPC comes and goes with a main route table, a default network ACL and a
			// default security group.
			Type:     "aws_route_table",
			Identity: Fields{"id": {{"resources[].ARN", RouteTableOfARN}}},
			Calls:    []string{"CreateVpcResourceCreation", "DeleteVpcResourceDeletion"},
			Seen:     []string{"CreateVpcResourceCreation", "DeleteVpcResourceDeletion"},
		},
		{
			Type: "aws_route",
			Identity: Fields{
				"route_table_id":              {{"request.routeTableId", ""}},
				"destination_cidr_block":      {{"request.destinationCidrBlock", CIDR}},
				"destination_ipv6_cidr_block": {{"request.destinationIpv6CidrBlock", CIDR}},
				"destination_prefix_list_id":  {{"request.destinationPrefixListId", ""}},
			},
			Optional: []string{"destination_cidr_block", "destination_ipv6_cidr_block", "destination_prefix_list_id"},
			Calls:    []string{"CreateRoute", "DeleteRoute", "ReplaceRoute"},
			Seen:     []string{"CreateRoute"},
		},
		{
			Type:     "aws_route",
			Identity: Fields{"route_table_id": {{"request.routeTableId", ""}}},
			GoesWith: []string{"DeleteRouteTable"},
			Seen:     []string{"DeleteRouteTable"},
		},
		{
			Type:     "aws_route_table_association",
			Identity: Fields{"id": {{"response.associationId", ""}}},
			Calls:    []string{"AssociateRouteTable"},
			Seen:     []string{"AssociateRouteTable"},
		},
		{
			Type:     "aws_route_table_association",
			Identity: Fields{"id": {{"request.associationId", ""}}},
			Calls:    []string{"DisassociateRouteTable", "ReplaceRouteTableAssociation"},
			Seen:     []string{"DisassociateRouteTable"},
		},
		{
			Type:     "aws_route_table_association",
			Identity: Fields{"id": {{"response.newAssociationId", ""}}},
			Calls:    []string{"ReplaceRouteTableAssociation"},
		},
		{
			Type:     "aws_network_acl",
			Identity: Fields{"id": {{"response.networkAcl.networkAclId", ""}}},
			Calls:    []string{"CreateNetworkAcl"},
		},
		{
			// ReplaceNetworkAclAssociation names the list that a subnet gets, and not the one
			// that it had.
			Type:     "aws_network_acl",
			Identity: Fields{"id": {{"request.networkAclId", ""}}},
			Calls: []string{
				"CreateNetworkAclEntry", "DeleteNetworkAcl", "DeleteNetworkAclEntry", "ReplaceNetworkAclAssociation",
				"ReplaceNetworkAclEntry",
			},
		},
		{
			Type:     "aws_network_acl",
			Identity: Fields{"id": {{"resources[].ARN", NetworkACLOfARN}}},
			Calls:    []string{"CreateVpcResourceCreation", "DeleteVpcResourceDeletion"},
			Seen:     []string{"CreateVpcResourceCreation", "DeleteVpcResourceDeletion"},
		},
		{
			Type: "aws_network_acl_rule",
			Identity: Fields{
				"egress":         {{"request.egress", ""}},
				"network_acl_id": {{"request.networkAclId", ""}},
				"rule_number":    {{"request.ruleNumber", ""}},
			},
			Calls: []string{"CreateNetworkAclEntry", "DeleteNetworkAclEntry", "ReplaceNetworkAclEntry"},
		},
		{
			Type:     "aws_network_acl_rule",
			Identity: Fields{"network_acl_id": {{"request.networkAclId", ""}}},
			GoesWith: []string{"DeleteNetworkAcl"},
		},
		{
			Type:     "aws_security_group",
			Identity: Fields{"id": {{"response.groupId", ""}}},
			Calls:    []string{"CreateSecurityGroup"},
			Seen:     []string{"CreateSecurityGroup"},
		},
		{
			Type:     "aws_security_group",
			Identity: Fields{"id": {{"request.groupId", ""}, {"response.groupId", ""}}},
			Calls:    []string{"DeleteSecurityGroup"},
			Seen:     []string{"DeleteSecurityGroup"},
		},
		{
			// A group in the default VPC can be named by its name alone. The rules in the
			// response then have its ID.
			Type:     "aws_security_group",
			Identity: Fields{"id": {{"request.groupId", ""}, {"response.securityGroupRuleSet.items[].groupId", ""}, {"response.revokedSecurityGroupRuleSet.items[].groupId", ""}}},
			Calls: []string{
				"AuthorizeSecurityGroupEgress", "AuthorizeSecurityGroupIngress", "ModifySecurityGroupRules",
				"RevokeSecurityGroupEgress", "RevokeSecurityGroupIngress", "UpdateSecurityGroupRuleDescriptionsEgress",
				"UpdateSecurityGroupRuleDescriptionsIngress",
			},
			Seen: []string{"AuthorizeSecurityGroupEgress", "AuthorizeSecurityGroupIngress", "RevokeSecurityGroupEgress"},
		},
		{
			Type:     "aws_security_group",
			Identity: Fields{"id": {{"resources[].ARN", SecurityGroupOfARN}}},
			Calls:    []string{"CreateVpcResourceCreation", "DeleteVpcResourceDeletion"},
			Seen:     []string{"CreateVpcResourceCreation", "DeleteVpcResourceDeletion"},
		},
		{
			Type:     "aws_default_security_group",
			Identity: Fields{"id": {{"request.groupId", ""}, {"response.securityGroupRuleSet.items[].groupId", ""}, {"response.revokedSecurityGroupRuleSet.items[].groupId", ""}}},
			Calls: []string{
				"AuthorizeSecurityGroupEgress", "AuthorizeSecurityGroupIngress", "ModifySecurityGroupRules",
				"RevokeSecurityGroupEgress", "RevokeSecurityGroupIngress", "UpdateSecurityGroupRuleDescriptionsEgress",
				"UpdateSecurityGroupRuleDescriptionsIngress",
			},
			Seen: []string{"AuthorizeSecurityGroupEgress", "AuthorizeSecurityGroupIngress", "RevokeSecurityGroupEgress"},
		},
		{
			Type:     "aws_default_security_group",
			Identity: Fields{"id": {{"resources[].ARN", SecurityGroupOfARN}}},
			Calls:    []string{"CreateVpcResourceCreation", "DeleteVpcResourceDeletion"},
			Seen:     []string{"CreateVpcResourceCreation", "DeleteVpcResourceDeletion"},
		},
		{
			Type:     "aws_vpc_security_group_ingress_rule",
			Identity: Fields{"id": {{"response.securityGroupRuleSet.items[].securityGroupRuleId", ""}}},
			Calls:    []string{"AuthorizeSecurityGroupIngress"},
			Seen:     []string{"AuthorizeSecurityGroupIngress"},
		},
		{
			Type:     "aws_vpc_security_group_ingress_rule",
			Identity: Fields{"id": {{"response.revokedSecurityGroupRuleSet.items[].securityGroupRuleId", ""}, {"request.securityGroupRuleIds.items[].securityGroupRuleId", ""}}},
			Calls:    []string{"RevokeSecurityGroupIngress"},
		},
		{
			Type:     "aws_vpc_security_group_ingress_rule",
			Identity: Fields{"id": {{"request.SecurityGroupRule[].securityGroupRuleId", ""}}},
			Calls:    []string{"ModifySecurityGroupRules"},
		},
		{
			Type:     "aws_vpc_security_group_ingress_rule",
			Identity: Fields{"id": {{"request.SecurityGroupRuleDescription[].securityGroupRuleId", ""}}},
			Calls:    []string{"UpdateSecurityGroupRuleDescriptionsIngress"},
		},
		{
			Type:     "aws_vpc_security_group_egress_rule",
			Identity: Fields{"id": {{"response.securityGroupRuleSet.items[].securityGroupRuleId", ""}}},
			Calls:    []string{"AuthorizeSecurityGroupEgress"},
			Seen:     []string{"AuthorizeSecurityGroupEgress"},
		},
		{
			Type:     "aws_vpc_security_group_egress_rule",
			Identity: Fields{"id": {{"response.revokedSecurityGroupRuleSet.items[].securityGroupRuleId", ""}, {"request.securityGroupRuleIds.items[].securityGroupRuleId", ""}}},
			Calls:    []string{"RevokeSecurityGroupEgress"},
			Seen:     []string{"RevokeSecurityGroupEgress"},
		},
		{
			Type:     "aws_vpc_security_group_egress_rule",
			Identity: Fields{"id": {{"request.SecurityGroupRule[].securityGroupRuleId", ""}}},
			Calls:    []string{"ModifySecurityGroupRules"},
		},
		{
			Type:     "aws_vpc_security_group_egress_rule",
			Identity: Fields{"id": {{"request.SecurityGroupRuleDescription[].securityGroupRuleId", ""}}},
			Calls:    []string{"UpdateSecurityGroupRuleDescriptionsEgress"},
		},
		{
			Type: "aws_vpc_security_group_vpc_association",
			Identity: Fields{
				"security_group_id": {{"request.groupId", ""}},
				"vpc_id":            {{"request.vpcId", ""}},
			},
			Calls: []string{"AssociateSecurityGroupVpc", "DisassociateSecurityGroupVpc"},
		},
		{
			Type:     "aws_vpc_security_group_vpc_association",
			Identity: Fields{"security_group_id": {{"request.groupId", ""}}},
			GoesWith: []string{"DeleteSecurityGroup"},
			Seen:     []string{"DeleteSecurityGroup"},
		},
		{
			Type:     "aws_vpc_security_group_vpc_association",
			Identity: Fields{"vpc_id": {{"request.vpcId", ""}}},
			GoesWith: []string{"DeleteVpc"},
			Seen:     []string{"DeleteVpc"},
		},
		{
			Type:     "aws_vpc_endpoint",
			Identity: Fields{"id": {{"response.vpcEndpoint.vpcEndpointId", ""}}},
			Calls:    []string{"CreateVpcEndpoint"},
		},
		{
			Type:     "aws_vpc_endpoint",
			Identity: Fields{"id": {{"request.vpcEndpointId", ""}}},
			Calls:    []string{"ModifyVpcEndpoint"},
		},
		{
			Type:     "aws_vpc_endpoint",
			Identity: Fields{"id": {{"request.VpcEndpointId[].content", ""}}},
			Calls:    []string{"AcceptVpcEndpointConnections", "DeleteVpcEndpoints", "RejectVpcEndpointConnections"},
		},
		{
			Type: "aws_vpc_endpoint_route_table_association",
			Identity: Fields{
				"route_table_id":  {{"request.RouteTableId[].content", ""}},
				"vpc_endpoint_id": {{"response.vpcEndpoint.vpcEndpointId", ""}},
			},
			Calls: []string{"CreateVpcEndpoint"},
		},
		{
			Type: "aws_vpc_endpoint_route_table_association",
			Identity: Fields{
				"route_table_id":  {{"request.AddRouteTableId[].content", ""}},
				"vpc_endpoint_id": {{"request.vpcEndpointId", ""}},
			},
			Calls: []string{"ModifyVpcEndpoint"},
		},
		{
			Type: "aws_vpc_endpoint_route_table_association",
			Identity: Fields{
				"route_table_id":  {{"request.RemoveRouteTableId[].content", ""}},
				"vpc_endpoint_id": {{"request.vpcEndpointId", ""}},
			},
			Calls: []string{"ModifyVpcEndpoint"},
		},
		{
			Type:     "aws_vpc_endpoint_route_table_association",
			Identity: Fields{"vpc_endpoint_id": {{"request.VpcEndpointId[].content", ""}}},
			GoesWith: []string{"DeleteVpcEndpoints"},
		},
		{
			Type:     "aws_vpc_endpoint_route_table_association",
			Identity: Fields{"route_table_id": {{"request.routeTableId", ""}}},
			GoesWith: []string{"DeleteRouteTable"},
			Seen:     []string{"DeleteRouteTable"},
		},
		{
			Type:     "aws_ec2_transit_gateway_metering_policy",
			Identity: Fields{"transit_gateway_metering_policy_id": {{"response.transitGatewayMeteringPolicy.transitGatewayMeteringPolicyId", ""}}},
			Calls:    []string{"CreateTransitGatewayMeteringPolicy"},
		},
		{
			Type:     "aws_ec2_transit_gateway_metering_policy",
			Identity: Fields{"transit_gateway_metering_policy_id": {{"request.transitGatewayMeteringPolicyId", ""}}},
			Calls:    []string{"DeleteTransitGatewayMeteringPolicy", "ModifyTransitGatewayMeteringPolicy"},
		},
		{
			Type: "aws_ec2_transit_gateway_policy_table_entry",
			Identity: Fields{
				"policy_rule_number":              {{"request.policyRuleNumber", ""}},
				"transit_gateway_policy_table_id": {{"request.transitGatewayPolicyTableId", ""}},
			},
			Calls: []string{
				"CreateTransitGatewayPolicyTableEntry", "DeleteTransitGatewayPolicyTableEntry", "ModifyTransitGatewayPolicyTableEntry",
			},
			GoesWith: []string{"DeleteTransitGatewayPolicyTable"},
		},
		{
			Type: "aws_ec2_transit_gateway_route",
			Identity: Fields{
				"destination_cidr_block":         {{"request.destinationCidrBlock", CIDR}},
				"transit_gateway_route_table_id": {{"request.transitGatewayRouteTableId", ""}},
			},
			Calls:    []string{"CreateTransitGatewayRoute", "DeleteTransitGatewayRoute", "ReplaceTransitGatewayRoute"},
			GoesWith: []string{"DeleteTransitGatewayRouteTable"},
		},
		{
			Type: "aws_ec2_transit_gateway_route_table_propagation",
			Identity: Fields{
				"transit_gateway_attachment_id":  {{"request.transitGatewayAttachmentId", ""}, {"response.propagation.transitGatewayAttachmentId", ""}},
				"transit_gateway_route_table_id": {{"request.transitGatewayRouteTableId", ""}},
			},
			Calls: []string{"DisableTransitGatewayRouteTablePropagation", "EnableTransitGatewayRouteTablePropagation"},
		},
		{
			Type:     "aws_ec2_transit_gateway_route_table_propagation",
			Identity: Fields{"transit_gateway_route_table_id": {{"request.transitGatewayRouteTableId", ""}}},
			GoesWith: []string{"DeleteTransitGatewayRouteTable"},
		},
		{
			Type:     "aws_ec2_transit_gateway_route_table_propagation",
			Identity: Fields{"transit_gateway_attachment_id": {{"request.transitGatewayAttachmentId", ""}}},
			GoesWith: []string{
				"DeleteTransitGatewayClientVpnAttachment", "DeleteTransitGatewayConnect",
				"DeleteTransitGatewayNetworkFunctionAttachment", "DeleteTransitGatewayPeeringAttachment",
				"DeleteTransitGatewayVpcAttachment",
			},
		},
		{
			Type:     "aws_ec2_network_insights_access_scope",
			Identity: Fields{"id": {{"response.networkInsightsAccessScope.networkInsightsAccessScopeId", ""}}},
			Calls:    []string{"CreateNetworkInsightsAccessScope"},
		},
		{
			Type:     "aws_ec2_network_insights_access_scope",
			Identity: Fields{"id": {{"request.networkInsightsAccessScopeId", ""}}},
			Calls:    []string{"DeleteNetworkInsightsAccessScope"},
		},
		{
			Type:     "aws_ec2_secondary_network",
			Identity: Fields{"id": {{"response.secondaryNetwork.secondaryNetworkId", ""}}},
			Calls:    []string{"CreateSecondaryNetwork"},
		},
		{
			Type:     "aws_ec2_secondary_network",
			Identity: Fields{"id": {{"request.secondaryNetworkId", ""}}},
			Calls:    []string{"DeleteSecondaryNetwork"},
		},
		{
			Type:     "aws_ec2_secondary_subnet",
			Identity: Fields{"id": {{"response.secondarySubnet.secondarySubnetId", ""}}},
			Calls:    []string{"CreateSecondarySubnet"},
		},
		{
			Type:     "aws_ec2_secondary_subnet",
			Identity: Fields{"id": {{"request.secondarySubnetId", ""}}},
			Calls:    []string{"DeleteSecondarySubnet"},
		},
	}, ec2Tags(
		"aws_default_security_group",
		"aws_default_vpc",
		"aws_ebs_volume",
		"aws_ebs_volume_copy",
		"aws_ec2_network_insights_access_scope",
		"aws_ec2_secondary_network",
		"aws_ec2_secondary_subnet",
		"aws_eip",
		"aws_flow_log",
		"aws_instance",
		"aws_internet_gateway",
		"aws_launch_template",
		"aws_nat_gateway",
		"aws_network_acl",
		"aws_network_interface",
		"aws_route_table",
		"aws_security_group",
		"aws_subnet",
		"aws_vpc",
		"aws_vpc_encryption_control",
		"aws_vpc_endpoint",
		"aws_vpc_security_group_egress_rule",
		"aws_vpc_security_group_ingress_rule",
	)),

	Identities: map[string]Fields{
		"aws_ec2_transit_gateway_route": {"destination_cidr_block": {{"destination_cidr_block", CIDR}}, "transit_gateway_route_table_id": {{"transit_gateway_route_table_id", ""}}},
		"aws_network_acl_rule":          {"egress": {{"egress", ""}}, "network_acl_id": {{"network_acl_id", ""}}, "rule_number": {{"rule_number", ""}}},
		"aws_route":                     {"destination_cidr_block": {{"destination_cidr_block", CIDR}}, "destination_ipv6_cidr_block": {{"destination_ipv6_cidr_block", CIDR}}, "destination_prefix_list_id": {{"destination_prefix_list_id", ""}}, "route_table_id": {{"route_table_id", ""}}},
	},

	Unnamed: map[string][]Form{
		"DeleteKeyPair": {{At: "request.keyPairId", Why: "a key pair deleted by its ID is not named, and the identity has the name"}},
		// The image's own attributes, and not its launch permissions.
		"ModifyImageAttribute": {
			{At: "request.description.value", Why: "an image's description is its own, and aws_ami has no identity"},
			{At: "request.imdsSupport.value", Why: "an image's IMDS support is its own, and aws_ami has no identity"},
		},
	},

	NotMapped: map[string][]string{
		"aws_ami, aws_ami_copy and aws_ami_from_instance have no identity": []string{
			"AttachImageWatermark", "CopyImage", "CreateImage", "DetachImageWatermark", "DisableFastLaunch", "DisableImage",
			"DisableImageDeprecation", "DisableImageDeregistrationProtection", "EnableFastLaunch", "EnableImage",
			"EnableImageDeprecation", "EnableImageDeregistrationProtection", "ImportImage", "RegisterImage",
			"RestoreImageFromRecycleBin",
		},
		"aws_customer_gateway has no identity":          []string{"CreateCustomerGateway", "DeleteCustomerGateway"},
		"aws_ebs_default_kms_key has no identity":       []string{"ModifyEbsDefaultKmsKeyId", "ResetEbsDefaultKmsKeyId"},
		"aws_ebs_fast_snapshot_restore has no identity": []string{"DisableFastSnapshotRestores", "EnableFastSnapshotRestores"},
		"aws_ebs_snapshot, aws_ebs_snapshot_copy and aws_ebs_snapshot_import have no identity": []string{
			"CopySnapshot", "CreateSnapshot", "CreateSnapshots", "DeleteSnapshot", "ImportSnapshot", "LockSnapshot",
			"ModifySnapshotTier", "RestoreSnapshotFromRecycleBin", "RestoreSnapshotTier", "UnlockSnapshot",
		},
		"aws_ec2_allowed_images_settings has no identity": []string{
			"DisableAllowedImagesSettings", "EnableAllowedImagesSettings", "ReplaceImageCriteriaInAllowedImagesSettings",
			"ReplaceImageInstanceTypeSpecification",
		},
		"aws_ec2_availability_zone_group has no identity": []string{"ModifyAvailabilityZoneGroup"},
		"aws_ec2_capacity_reservation and aws_ec2_capacity_block_reservation have no identity": []string{
			"CancelCapacityReservation", "CancelCapacityReservationFleets", "CreateCapacityReservation",
			"CreateCapacityReservationBySplitting", "CreateCapacityReservationFleet",
			"CreateInterruptibleCapacityReservationAllocation", "ModifyCapacityReservation", "ModifyCapacityReservationFleet",
			"MoveCapacityReservationInstances", "PurchaseCapacityBlock", "PurchaseCapacityBlockExtension",
			"UpdateInterruptibleCapacityReservationAllocation",
		},
		"aws_ec2_carrier_gateway has no identity": []string{"CreateCarrierGateway", "DeleteCarrierGateway"},
		"aws_ec2_client_vpn_endpoint, aws_ec2_client_vpn_authorization_rule, aws_ec2_client_vpn_network_association and aws_ec2_client_vpn_route have no identity": []string{
			"ApplySecurityGroupsToClientVpnTargetNetwork", "AssociateClientVpnTargetNetwork", "AuthorizeClientVpnIngress",
			"CreateClientVpnEndpoint", "CreateClientVpnRoute", "DeleteClientVpnEndpoint",
			"DeleteClientVpnEndpointAuthorizationPolicy", "DeleteClientVpnRoute", "DisassociateClientVpnTargetNetwork",
			"ImportClientVpnClientCertificateRevocationList", "ModifyClientVpnEndpoint",
			"ModifyClientVpnEndpointAuthorizationPolicy", "RevokeClientVpnIngress",
		},
		"aws_ec2_default_credit_specification has no identity": []string{"ModifyDefaultCreditSpecification"},
		"aws_ec2_fleet has no identity":                        []string{"CreateFleet", "DeleteFleets", "ModifyFleet"},
		"aws_ec2_host has no identity":                         []string{"AllocateHosts", "ModifyHosts", "ReleaseHosts"},
		"aws_ec2_instance_connect_endpoint has no identity":    []string{"CreateInstanceConnectEndpoint", "DeleteInstanceConnectEndpoint", "ModifyInstanceConnectEndpoint"},
		"aws_ec2_instance_metadata_defaults has no identity":   []string{"ModifyInstanceMetadataDefaults"},
		"aws_ec2_local_gateway_route, aws_ec2_local_gateway_route_table, aws_ec2_local_gateway_route_table_vpc_association and aws_ec2_local_gateway_route_table_virtual_interface_group_association have no identity": []string{
			"CreateLocalGatewayRoute", "CreateLocalGatewayRouteTable",
			"CreateLocalGatewayRouteTableVirtualInterfaceGroupAssociation", "CreateLocalGatewayRouteTableVpcAssociation",
			"DeleteLocalGatewayRoute", "DeleteLocalGatewayRouteTable",
			"DeleteLocalGatewayRouteTableVirtualInterfaceGroupAssociation", "DeleteLocalGatewayRouteTableVpcAssociation",
			"ModifyLocalGatewayRoute",
		},
		"aws_ec2_managed_prefix_list and aws_ec2_managed_prefix_list_entry have no identity": []string{"CreateManagedPrefixList", "DeleteManagedPrefixList", "ModifyManagedPrefixList", "RestoreManagedPrefixListVersion"},
		"aws_ec2_network_insights_analysis and aws_ec2_network_insights_path have no identity": []string{
			"CreateNetworkInsightsPath", "DeleteNetworkInsightsAnalysis", "DeleteNetworkInsightsPath",
			"StartNetworkInsightsAnalysis",
		},
		"aws_ec2_subnet_cidr_reservation has no identity": []string{"CreateSubnetCidrReservation", "DeleteSubnetCidrReservation"},
		"aws_ec2_traffic_mirror_filter, aws_ec2_traffic_mirror_filter_rule, aws_ec2_traffic_mirror_session and aws_ec2_traffic_mirror_target have no identity": []string{
			"CreateTrafficMirrorFilter", "CreateTrafficMirrorFilterRule", "CreateTrafficMirrorSession",
			"CreateTrafficMirrorTarget", "DeleteTrafficMirrorFilter", "DeleteTrafficMirrorFilterRule",
			"DeleteTrafficMirrorSession", "DeleteTrafficMirrorTarget", "ModifyTrafficMirrorFilterNetworkServices",
			"ModifyTrafficMirrorFilterRule", "ModifyTrafficMirrorSession",
		},
		"aws_ec2_transit_gateway has no identity":                       []string{"CreateTransitGateway", "DeleteTransitGateway", "ModifyTransitGateway"},
		"aws_ec2_transit_gateway_connect has no identity":               []string{"CreateTransitGatewayConnect"},
		"aws_ec2_transit_gateway_connect_peer has no identity":          []string{"CreateTransitGatewayConnectPeer", "DeleteTransitGatewayConnectPeer"},
		"aws_ec2_transit_gateway_metering_policy_entry has no identity": []string{"CreateTransitGatewayMeteringPolicyEntry", "DeleteTransitGatewayMeteringPolicyEntry"},
		"aws_ec2_transit_gateway_multicast_domain and aws_ec2_transit_gateway_multicast_domain_association have no identity": []string{
			"AcceptTransitGatewayMulticastDomainAssociations", "AssociateTransitGatewayMulticastDomain",
			"CreateTransitGatewayMulticastDomain", "DeleteTransitGatewayMulticastDomain",
			"DisassociateTransitGatewayMulticastDomain", "RejectTransitGatewayMulticastDomainAssociations",
		},
		"aws_ec2_transit_gateway_multicast_group_member and aws_ec2_transit_gateway_multicast_group_source have no identity": []string{
			"DeregisterTransitGatewayMulticastGroupMembers", "DeregisterTransitGatewayMulticastGroupSources",
			"RegisterTransitGatewayMulticastGroupMembers", "RegisterTransitGatewayMulticastGroupSources",
		},
		"aws_ec2_transit_gateway_peering_attachment and aws_ec2_transit_gateway_peering_attachment_accepter have no identity": []string{
			"AcceptTransitGatewayPeeringAttachment", "CreateTransitGatewayPeeringAttachment",
			"RejectTransitGatewayPeeringAttachment",
		},
		"aws_ec2_transit_gateway_policy_table and aws_ec2_transit_gateway_policy_table_association have no identity": []string{"AssociateTransitGatewayPolicyTable", "CreateTransitGatewayPolicyTable", "DisassociateTransitGatewayPolicyTable"},
		"aws_ec2_transit_gateway_prefix_list_reference has no identity": []string{
			"CreateTransitGatewayPrefixListReference", "DeleteTransitGatewayPrefixListReference",
			"ModifyTransitGatewayPrefixListReference",
		},
		"aws_ec2_transit_gateway_route_table and aws_ec2_transit_gateway_route_table_association have no identity": []string{"AssociateTransitGatewayRouteTable", "CreateTransitGatewayRouteTable", "DisassociateTransitGatewayRouteTable"},
		"aws_ec2_transit_gateway_vpc_attachment and aws_ec2_transit_gateway_vpc_attachment_accepter have no identity": []string{
			"AcceptTransitGatewayVpcAttachment", "CreateTransitGatewayVpcAttachment", "ModifyTransitGatewayVpcAttachment",
			"RejectTransitGatewayVpcAttachment",
		},
		"aws_egress_only_internet_gateway has no identity": []string{"CreateEgressOnlyInternetGateway", "DeleteEgressOnlyInternetGateway"},
		"aws_network_interface_permission has no identity": []string{"CreateNetworkInterfacePermission", "DeleteNetworkInterfacePermission"},
		"aws_placement_group has no identity": []string{
			"AttachResourcesToPlacementGroup", "CreatePlacementGroup", "DeletePlacementGroup", "DetachResourcesFromPlacementGroup",
		},
		"aws_snapshot_create_volume_permission has no identity": []string{"ModifySnapshotAttribute", "ResetSnapshotAttribute"},
		"aws_spot_datafeed_subscription has no identity":        []string{"CreateSpotDatafeedSubscription", "DeleteSpotDatafeedSubscription"},
		"aws_spot_fleet_request and aws_spot_instance_request have no identity": []string{
			"CancelSpotFleetRequests", "CancelSpotInstanceRequests", "ModifySpotFleetRequest", "RequestSpotFleet",
			"RequestSpotInstances",
		},
		"aws_verifiedaccess_endpoint, aws_verifiedaccess_group, aws_verifiedaccess_instance and aws_verifiedaccess_trust_provider have no identity": []string{
			"AssociateVerifiedAccessInstanceWebAcl", "AttachVerifiedAccessTrustProvider", "CreateVerifiedAccessEndpoint",
			"CreateVerifiedAccessGroup", "CreateVerifiedAccessInstance", "CreateVerifiedAccessTrustProvider",
			"DeleteVerifiedAccessEndpoint", "DeleteVerifiedAccessGroup", "DeleteVerifiedAccessInstance",
			"DeleteVerifiedAccessTrustProvider", "DetachVerifiedAccessTrustProvider", "DisassociateVerifiedAccessInstanceWebAcl",
			"ModifyVerifiedAccessEndpoint", "ModifyVerifiedAccessEndpointPolicy", "ModifyVerifiedAccessGroup",
			"ModifyVerifiedAccessGroupPolicy", "ModifyVerifiedAccessInstance", "ModifyVerifiedAccessInstanceLoggingConfiguration",
			"ModifyVerifiedAccessTrustProvider",
		},
		"aws_vpc_block_public_access_options and aws_vpc_block_public_access_exclusion have no identity": []string{
			"CreateVpcBlockPublicAccessExclusion", "DeleteVpcBlockPublicAccessExclusion", "ModifyVpcBlockPublicAccessExclusion",
			"ModifyVpcBlockPublicAccessOptions",
		},
		"aws_vpc_dhcp_options has no identity": []string{"CreateDhcpOptions", "DeleteDhcpOptions"},
		"aws_vpc_endpoint_connection_notification has no identity": []string{
			"CreateVpcEndpointConnectionNotification", "DeleteVpcEndpointConnectionNotifications",
			"ModifyVpcEndpointConnectionNotification",
		},
		"aws_vpc_endpoint_service and aws_vpc_endpoint_service_allowed_principal have no identity": []string{
			"CreateVpcEndpointServiceConfiguration", "DeleteVpcEndpointServiceConfigurations",
			"ModifyVpcEndpointServiceConfiguration", "ModifyVpcEndpointServicePermissions",
		},
		"aws_vpc_ipam, aws_vpc_ipam_pool, aws_vpc_ipam_pool_cidr, aws_vpc_ipam_pool_cidr_allocation, aws_vpc_ipam_resource_discovery and aws_vpc_ipam_scope have no identity": []string{
			"AllocateIpamPoolCidr", "AssociateIpamResourceDiscovery", "CreateIpam", "CreateIpamPool",
			"CreateIpamResourceDiscovery", "CreateIpamScope", "DeleteIpam", "DeleteIpamPool", "DeleteIpamResourceDiscovery",
			"DeleteIpamScope", "DeprovisionIpamPoolCidr", "DisableIpamOrganizationAdminAccount",
			"DisassociateIpamResourceDiscovery", "EnableIpamOrganizationAdminAccount", "ModifyIpam", "ModifyIpamPool",
			"ModifyIpamPoolAllocation", "ModifyIpamResourceDiscovery", "ModifyIpamScope", "ProvisionIpamPoolCidr",
			"ReleaseIpamPoolAllocation",
		},
		"aws_vpc_network_performance_metric_subscription has no identity": []string{"DisableAwsNetworkPerformanceMetricSubscription", "EnableAwsNetworkPerformanceMetricSubscription"},
		"aws_vpc_peering_connection, aws_vpc_peering_connection_accepter and aws_vpc_peering_connection_options have no identity": []string{
			"AcceptVpcPeeringConnection", "CreateVpcPeeringConnection", "DeleteVpcPeeringConnection",
			"ModifyVpcPeeringConnectionOptions", "RejectVpcPeeringConnection",
		},
		"aws_vpc_route_server, aws_vpc_route_server_endpoint and aws_vpc_route_server_peer have no identity": []string{
			"AssociateRouteServer", "CreateRouteServer", "CreateRouteServerEndpoint", "CreateRouteServerPeer", "DeleteRouteServer",
			"DeleteRouteServerEndpoint", "DeleteRouteServerPeer", "DisableRouteServerPropagation", "DisassociateRouteServer",
			"EnableRouteServerPropagation", "ModifyRouteServer",
		},
		"aws_vpn_concentrator has no identity": []string{"CreateVpnConcentrator", "DeleteVpnConcentrator"},
		"aws_vpn_connection and aws_vpn_connection_route have no identity": []string{
			"CreateVpnConnection", "CreateVpnConnectionRoute", "DeleteVpnConnection", "DeleteVpnConnectionRoute",
			"ModifyVpnConnection", "ModifyVpnConnectionOptions", "ModifyVpnTunnelCertificate", "ModifyVpnTunnelOptions",
		},
		"aws_vpn_gateway and aws_vpn_gateway_attachment have no identity":       []string{"AttachVpnGateway", "CreateVpnGateway", "DeleteVpnGateway", "DetachVpnGateway"},
		"it makes objects that no configuration has yet, with IDs of their own": []string{"ImportInstance", "ImportVolume"},
		"no resource type manages it": []string{
			"AcceptReservedInstancesExchangeQuote", "AcceptTransitGatewayClientVpnAttachment",
			"AcceptTransitGatewaySseConnectAttachment", "AdvertiseByoipCidr", "AssociateApplicationStatusCheck",
			"AssociateEnclaveCertificateIamRole", "AssociateInstanceEventWindow", "AssociateIpamByoasn", "AssociateTrunkInterface",
			"BatchModifyIpamRoutingPolicyRegistrations", "CancelReservedInstancesListing", "CopyFpgaImage",
			"CreateApplicationStatusCheck", "CreateCapacityManagerDataExport", "CreateCoipCidr", "CreateCoipPool",
			"CreateCoipPoolPermission", "CreateFpgaImage", "CreateInstanceEventWindow",
			"CreateIpamExternalResourceVerificationToken", "CreateIpamInternetRegistryAssociation", "CreateIpamPolicy",
			"CreateIpamPrefixListResolver", "CreateIpamPrefixListResolverTarget", "CreateIpamRoutingPolicyRegistration",
			"CreateLocalGatewayRouteTablePermission", "CreateLocalGatewayVirtualInterface",
			"CreateLocalGatewayVirtualInterfaceGroup", "CreateMetricCategory", "CreateNetworkingFlexCostAllocationPolicy",
			"CreateOdbNetworkPeering", "CreatePublicIpv4Pool", "CreateReservedInstancesListing", "CreateSecondaryNetworkAcl",
			"CreateSecondaryNetworkAclAssociation", "CreateTransitGatewayNetworkFunctionAttachment",
			"CreateTransitGatewayRouteTableAnnouncement", "CreateVirtualEdgeNetworkGateway",
			"CreateVirtualEdgeNetworkGatewayRouteTable", "CreateVirtualEdgeNetworkGatewayRouteTableAssociation",
			"CreateVirtualEdgeNetworkRouteServerPeer", "DeleteApplicationStatusCheck", "DeleteCapacityManagerDataExport",
			"DeleteCoipCidr", "DeleteCoipPool", "DeleteCoipPoolPermission", "DeleteFpgaImage", "DeleteInstanceEventWindow",
			"DeleteIpamExternalResourceVerificationToken", "DeleteIpamInternetRegistryAssociation", "DeleteIpamPolicy",
			"DeleteIpamPrefixListResolver", "DeleteIpamPrefixListResolverTarget", "DeleteIpamRoutingPolicyRegistration",
			"DeleteLocalGatewayRouteTablePermission", "DeleteLocalGatewayVirtualInterface",
			"DeleteLocalGatewayVirtualInterfaceGroup", "DeleteOdbNetworkPeering", "DeletePublicIpv4Pool",
			"DeleteQueuedReservedInstances", "DeleteResourcePolicy", "DeleteTransitGatewayRouteTableAnnouncement",
			"DeprovisionByoipCidr", "DeprovisionIpamByoasn", "DeprovisionPublicIpv4PoolCidr",
			"DeregisterInstanceEventNotificationAttributes", "DisableApplicationStatusCheckSuppression",
			"DisableInstanceSqlHaStandbyDetections", "DisableIpamPolicy", "DisassociateApplicationStatusCheck",
			"DisassociateEnclaveCertificateIamRole", "DisassociateInstanceEventWindow", "DisassociateIpamByoasn",
			"DisassociateTrunkInterface", "EnableApplicationStatusCheckSuppression", "EnableInstanceSqlHaStandbyDetections",
			"EnableIpamInternetRegistryAssociation", "EnableIpamPolicy", "EnableReachabilityAnalyzerOrganizationSharing",
			"ImportByoipCidrToIpam", "ModifyAccountVpcEncryptionControl", "ModifyApplicationStatusCheck",
			"ModifyFpgaImageAttribute", "ModifyIdFormat", "ModifyIdentityIdFormat", "ModifyInstanceEventWindow",
			"ModifyIpamPolicyAllocationRules", "ModifyIpamPrefixListResolver", "ModifyIpamPrefixListResolverTarget",
			"ModifyIpamResourceCidr", "ModifyIpamRoutingPolicyRegistration", "ModifyOdbNetworkPeering", "ModifyReservedInstances",
			"ModifyTransitGatewayAttachmentNatConfiguration", "ModifyTransitGatewayNetworkFunctionAttachment",
			"MoveByoipCidrToIpam", "ProvisionByoipCidr", "ProvisionIpamByoasn", "ProvisionPublicIpv4PoolCidr",
			"PurchaseHostReservation", "PurchaseReservedInstancesOffering", "PurchaseScheduledInstances", "PutResourcePolicy",
			"RegisterInstanceEventNotificationAttributes", "RejectTransitGatewayClientVpnAttachment",
			"RejectTransitGatewaySseConnectAttachment", "ResetFpgaImageAttribute", "UpdateCapacityManagerMonitoredTagKeys",
			"WithdrawByoipCidr",
		},
		"the event names an association or an attachment, and none of what it joins": []string{"DetachNetworkInterface", "DisassociateAddress"},
		"the new address of a transfer is not in a configuration yet":                []string{"AcceptAddressTransfer"},
		"the permission is the other account's, which cannot see the image's list":   []string{"CancelImageLaunchPermission"},
	},
	Ignored: map[string][]string{
		"it settles who pays or who may see": []string{
			"AcceptCapacityReservationBillingOwnership", "AssociateCapacityReservationBillingOwner",
			"DisassociateCapacityReservationBillingOwner", "ModifyManagedResourceVisibility",
			"ModifyVpcEndpointPayerResponsibility", "ModifyVpcEndpointServicePayerResponsibility",
			"RejectCapacityReservationBillingOwnership",
		},
		"EC2-Classic is retired": []string{
			"AttachClassicLinkVpc", "DetachClassicLinkVpc", "DisableVpcClassicLink", "DisableVpcClassicLinkDnsSupport",
			"EnableVpcClassicLink", "EnableVpcClassicLinkDnsSupport", "MoveAddressToVpc", "RestoreAddressToClassic",
		},
		"it runs, copies or reports something and configures nothing": []string{
			"BundleInstance", "CancelBundleTask", "CancelConversionTask", "CancelDeclarativePoliciesReport", "CancelExportTask",
			"CancelImportTask", "ConfirmProductInstance", "CreateCapacityReservationCancellationQuote",
			"CreateCapacityReservationDateChangeQuote", "CreateDelegateMacVolumeOwnershipTask", "CreateImageUsageReport",
			"CreateInstanceExportTask", "CreateMacSystemIntegrityProtectionModificationTask", "CreateRestoreImageTask",
			"CreateStoreImageTask", "DeleteImageUsageReport", "DeleteNetworkInsightsAccessScopeAnalysis", "EnableVolumeIO",
			"ExportImage", "ExportTransitGatewayRoutes", "FailoverVolumes", "InjectApiError", "InjectVolumeIOLatency",
			"ModifyInstanceEventStartTime", "ModifyVolumeAttribute", "PauseVolumeIO", "RebootInstances", "ReplaceVpnTunnel",
			"ReportInstanceStatus", "SendDiagnosticInterrupt", "SendSpotInstanceInterruptions", "StartDeclarativePoliciesReport",
			"StartNetworkInsightsAccessScopeAnalysis", "StartVpcEndpointServicePrivateDnsVerification",
			"TerminateClientVpnConnections",
		},
		"no resource of the address holds an offer to transfer it": []string{"DisableAddressTransfer", "EnableAddressTransfer"},
		"the snapshot's volume is in another account":              []string{"SharedSnapshotVolumeCreated"},
		"it says that an attachment of a network interface completed, and the call that attached it is the change": []string{
			"NetworkInterfaceAttachmentCompleted",
		},
	},
}

// ec2Tags are the rules for the tags of the types whose identity is an ID. The
// calls take the IDs of objects of any type, and an ID is of one object.
func ec2Tags(types ...string) []Rule {
	id := []From{{"request.resourcesSet.items[].resourceId", ""}}
	calls := []string{"CreateTags", "DeleteTags"}
	rules := []Rule{{
		Type:     "aws_ec2_transit_gateway_metering_policy",
		Identity: Fields{"transit_gateway_metering_policy_id": id},
		Calls:    calls,
	}}
	for _, typ := range types {
		rules = append(rules, Rule{Type: typ, Identity: Fields{"id": id}, Calls: calls})
	}
	return rules
}
