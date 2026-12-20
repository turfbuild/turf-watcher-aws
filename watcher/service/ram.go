package service

// RAM names a resource share, a permission and their associations by ARNs.
// A share's associations are its principals, resources and sources, which
// one call adds or takes away in lists: each element is an association.
// Deleting a share takes its associations along. The share itself has no
// identity, and neither does the acceptance of an invitation to one.
var ram = Service{
	Source: "ram.amazonaws.com",
	// RAM makes a share of its own for a resource policy that another service
	// sets, such as CodeBuild's PutResourcePolicy.
	Internal: []string{"CreateResourceShareFromPolicy"},

	Rules: []Rule{
		{
			Type:     "aws_ram_permission",
			Identity: Fields{"arn": {{"response.permission.arn", ""}}},
			Calls:    []string{"CreatePermission", "PromotePermissionCreatedFromPolicy"},
			Seen:     []string{"CreatePermission"},
		},
		{
			Type:     "aws_ram_permission",
			Identity: Fields{"arn": {{"request.permissionArn", ""}}},
			Calls: []string{
				"CreatePermissionVersion", "DeletePermission", "DeletePermissionVersion", "SetDefaultPermissionVersion",
				"UpdatePermission",
			},
			Seen: []string{"CreatePermissionVersion", "DeletePermission"},
		},
		{
			Type:     "aws_ram_permission",
			Identity: Fields{"arn": {{"request.resourceArn", RAMPermissionARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"TagResource", "UntagResource"},
		},
		{
			Type: "aws_ram_principal_association",
			Identity: Fields{
				"principal":          {{"request.principals[]", ""}},
				"resource_share_arn": {{"request.resourceShareArn", ""}},
			},
			Calls: []string{"AssociateResourceShare", "DisassociateResourceShare"},
		},
		{
			Type:     "aws_ram_principal_association",
			Identity: Fields{"resource_share_arn": {{"request.resourceShareArn", ""}}},
			GoesWith: []string{"DeleteResourceShare"},
			Seen:     []string{"DeleteResourceShare"},
		},
		{
			Type: "aws_ram_resource_association",
			Identity: Fields{
				"resource_arn":       {{"request.resourceArns[]", ""}},
				"resource_share_arn": {{"request.resourceShareArn", ""}},
			},
			Calls: []string{"AssociateResourceShare", "DisassociateResourceShare"},
			Seen:  []string{"AssociateResourceShare", "DisassociateResourceShare"},
		},
		{
			Type:     "aws_ram_resource_association",
			Identity: Fields{"resource_share_arn": {{"request.resourceShareArn", ""}}},
			GoesWith: []string{"DeleteResourceShare"},
			Seen:     []string{"DeleteResourceShare"},
		},
		{
			// The principals, resources and sources of one share.
			Type:     "aws_ram_resource_share_associations_exclusive",
			Identity: Fields{"resource_share_arn": {{"request.resourceShareArn", ""}}},
			Calls:    []string{"AssociateResourceShare", "DeleteResourceShare", "DisassociateResourceShare"},
			Seen:     []string{"AssociateResourceShare", "DeleteResourceShare", "DisassociateResourceShare"},
		},
	},
	Unnamed: map[string][]Form{
		"TagResource":   {{At: "request.resourceShareArn", Why: "aws_ram_resource_share has no identity"}},
		"UntagResource": {{At: "request.resourceShareArn", Why: "aws_ram_resource_share has no identity"}},
	},

	NotMapped: map[string][]string{
		"aws_ram_resource_share has no identity": {
			"AssociateResourceSharePermission", "CreateResourceShare", "DisassociateResourceSharePermission",
			"CreateResourceShareFromPolicy", "PromoteResourceShareCreatedFromPolicy", "ReplacePermissionAssociations",
			"UpdateResourceShare",
		},
		"aws_ram_resource_share_accepter has no identity":   {"AcceptResourceShareInvitation", "RejectResourceShareInvitation"},
		"aws_ram_sharing_with_organization has no identity": {"EnableSharingWithAwsOrganization"},
	},
	Ignored: map[string][]string{
		"it is a permission and not a call": {"DeleteCustomerManagedPermissionPolicy", "PutCustomerManagedPermissionPolicy"},
	},
}
