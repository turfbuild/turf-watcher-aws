package service

// RAM names a resource share, a permission and their associations by ARNs.
// A share's associations are its principals, resources and sources, which
// one call adds or takes away in lists: each element is an association.
// Deleting a share takes its associations along. RAM records each
// association that it makes or takes away by an event of its own as well,
// also when it takes one away by itself, as when the shared resource is
// deleted: the share is in the event's resources, and the resource or
// principal in its additionalEventData. The share itself has no identity, and
// neither does the acceptance of an invitation to one.
var ram = Service{
	Source: "ram.amazonaws.com",
	// RAM makes a share of its own for a resource policy that another service
	// sets, such as CodeBuild's PutResourcePolicy, and records associations
	// by events of its own.
	Internal: []string{"CreateResourceShareAssociation", "CreateResourceShareFromPolicy", "RemoveResourceShareAssociation"},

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
			// RAM's own record of a resource that it associated with a share,
			// or took away.
			Type: "aws_ram_resource_association",
			Identity: Fields{
				"resource_arn":       {{"additional.AssociatedResource", ""}, {"additional.DisassociatedResourceArn", ""}},
				"resource_share_arn": {{"resources[].ARN", RAMShareARN}},
			},
			Calls: []string{"CreateResourceShareAssociation", "RemoveResourceShareAssociation"},
			Seen:  []string{"CreateResourceShareAssociation", "RemoveResourceShareAssociation"},
		},
		{
			// RAM's own record of a principal that it took away from a share.
			Type: "aws_ram_principal_association",
			Identity: Fields{
				"principal":          {{"additional.DisassociatedPrincipal", ""}},
				"resource_share_arn": {{"resources[].ARN", RAMShareARN}},
			},
			Calls: []string{"RemoveResourceShareAssociation"},
			Seen:  []string{"RemoveResourceShareAssociation"},
		},
		{
			// RAM's own record of any association but a permission's.
			Type:     "aws_ram_resource_share_associations_exclusive",
			Identity: Fields{"resource_share_arn": {{"resources[].ARN", RAMShareARN}}},
			Unless:   []From{{"additional.PermissionArn", ""}},
			Calls:    []string{"CreateResourceShareAssociation", "RemoveResourceShareAssociation"},
			Seen:     []string{"CreateResourceShareAssociation", "RemoveResourceShareAssociation"},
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
		"CreateResourceShareAssociation": ramPermissionAssociated,
		"RemoveResourceShareAssociation": ramPermissionAssociated,
		"TagResource":                    {{At: "request.resourceShareArn", Why: "aws_ram_resource_share has no identity"}},
		"UntagResource":                  {{At: "request.resourceShareArn", Why: "aws_ram_resource_share has no identity"}},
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

// ramPermissionAssociated is RAM's own record of a permission that it
// associated with a share, or took away.
var ramPermissionAssociated = []Form{{At: "additional.PermissionArn", Why: "a share's permissions are the share's, and aws_ram_resource_share has no identity"}}
