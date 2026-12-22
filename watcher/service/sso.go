package service

// IAM Identity Center names everything by its instance's ARN and the ARNs of
// what the instance has: a permission set, permissionSet/instance/ps-…, an
// application, application/instance/apl-…, and a trusted token issuer,
// trustedTokenIssuer/instance/tti-…. A permission set's policies are named
// by the permission set and the policy, and an exclusive list of them by the
// permission set alone. Deleting a permission set takes its policies along,
// and deleting an application its assignment configuration. Permission sets
// and the instance have no identity.
var sso = Service{
	Source: "sso.amazonaws.com",

	Rules: []Rule{
		{
			Type: "aws_ssoadmin_account_assignment",
			Identity: Fields{
				"instance_arn":       {{"request.instanceArn", ""}},
				"permission_set_arn": {{"request.permissionSetArn", ""}},
				"principal_id":       {{"request.principalId", ""}},
				"principal_type":     {{"request.principalType", ""}},
				"target_id":          {{"request.targetId", ""}},
				"target_type":        {{"request.targetType", ""}},
			},
			Calls: []string{"CreateAccountAssignment", "DeleteAccountAssignment"},
		},
		{
			Type:     "aws_ssoadmin_application",
			Identity: Fields{"arn": {{"response.applicationArn", ""}}},
			Calls:    []string{"CreateApplication"},
		},
		{
			Type:     "aws_ssoadmin_application",
			Identity: Fields{"arn": {{"request.applicationArn", ""}}},
			Calls:    []string{"DeleteApplication", "UpdateApplication"},
		},
		{
			Type:     "aws_ssoadmin_application",
			Identity: Fields{"arn": {{"request.resourceArn", SSOApplicationARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_ssoadmin_application_assignment_configuration",
			Identity: Fields{"application_arn": {{"request.applicationArn", ""}}},
			Calls:    []string{"DeleteApplication", "PutApplicationAssignmentConfiguration"},
		},
		{
			Type: "aws_ssoadmin_customer_managed_policy_attachments_exclusive",
			Identity: Fields{
				"instance_arn":       {{"request.instanceArn", ""}},
				"permission_set_arn": {{"request.permissionSetArn", ""}},
			},
			Calls: []string{
				"AttachCustomerManagedPolicyReferenceToPermissionSet", "DeletePermissionSet",
				"DetachCustomerManagedPolicyReferenceFromPermissionSet",
			},
		},
		{
			Type: "aws_ssoadmin_managed_policy_attachment",
			Identity: Fields{
				"instance_arn":       {{"request.instanceArn", ""}},
				"managed_policy_arn": {{"request.managedPolicyArn", ""}},
				"permission_set_arn": {{"request.permissionSetArn", ""}},
			},
			Calls: []string{"AttachManagedPolicyToPermissionSet", "DetachManagedPolicyFromPermissionSet"},
		},
		{
			Type: "aws_ssoadmin_managed_policy_attachment",
			Identity: Fields{
				"instance_arn":       {{"request.instanceArn", ""}},
				"permission_set_arn": {{"request.permissionSetArn", ""}},
			},
			GoesWith: []string{"DeletePermissionSet"},
		},
		{
			Type: "aws_ssoadmin_managed_policy_attachments_exclusive",
			Identity: Fields{
				"instance_arn":       {{"request.instanceArn", ""}},
				"permission_set_arn": {{"request.permissionSetArn", ""}},
			},
			Calls: []string{"AttachManagedPolicyToPermissionSet", "DeletePermissionSet", "DetachManagedPolicyFromPermissionSet"},
		},
		{
			Type: "aws_ssoadmin_region",
			Identity: Fields{
				"instance_arn": {{"request.instanceArn", ""}},
				"region_name":  {{"request.regionName", ""}},
			},
			Calls: []string{"AddRegion", "RemoveRegion"},
		},
		{
			Type:     "aws_ssoadmin_trusted_token_issuer",
			Identity: Fields{"arn": {{"response.trustedTokenIssuerArn", ""}}},
			Calls:    []string{"CreateTrustedTokenIssuer"},
		},
		{
			Type:     "aws_ssoadmin_trusted_token_issuer",
			Identity: Fields{"arn": {{"request.trustedTokenIssuerArn", ""}}},
			Calls:    []string{"DeleteTrustedTokenIssuer", "UpdateTrustedTokenIssuer"},
		},
		{
			Type:     "aws_ssoadmin_trusted_token_issuer",
			Identity: Fields{"arn": {{"request.resourceArn", SSOTrustedTokenIssuerARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
	},
	Unnamed: map[string][]Form{
		"TagResource":   ssoTagged,
		"UntagResource": ssoTagged,
	},

	NotMapped: map[string][]string{
		"aws_ssoadmin_application_access_scope has no identity": {"DeleteApplicationAccessScope", "PutApplicationAccessScope"},
		"aws_ssoadmin_application_assignment has no identity":   {"CreateApplicationAssignment", "DeleteApplicationAssignment"},
		"aws_ssoadmin_instance_access_control_attributes has no identity": {
			"CreateInstanceAccessControlAttributeConfiguration", "DeleteInstanceAccessControlAttributeConfiguration",
			"UpdateInstanceAccessControlAttributeConfiguration",
		},
		"aws_ssoadmin_permission_set has no identity":                  {"CreatePermissionSet", "UpdatePermissionSet"},
		"aws_ssoadmin_permission_set_inline_policy has no identity":    {"DeleteInlinePolicyFromPermissionSet", "PutInlinePolicyToPermissionSet"},
		"aws_ssoadmin_permissions_boundary_attachment has no identity": {"DeletePermissionsBoundaryFromPermissionSet", "PutPermissionsBoundaryToPermissionSet"},
		"no resource type manages the instance, or an application's grants, authentication methods or sessions": {
			"CreateInstance", "DeleteApplicationAuthenticationMethod", "DeleteApplicationGrant", "DeleteInstance",
			"PutApplicationAuthenticationMethod", "PutApplicationGrant", "PutApplicationSessionConfiguration", "UpdateInstance",
		},
	},
	Ignored: map[string][]string{
		"it provisions a permission set in accounts, and configures nothing": {"ProvisionPermissionSet"},
		"it is a permission and not a call": {
			"AssociateDirectory", "CreateApplicationInstanceCertificate", "DeleteApplicationInstanceCertificate",
			"DisassociateDirectory", "ImportApplicationInstanceServiceProviderMetadata", "PutMfaDeviceManagementForDirectory",
			"UpdateApplicationInstanceActiveCertificate", "UpdateApplicationInstanceResponseConfiguration",
			"UpdateApplicationInstanceResponseSchemaConfiguration", "UpdateApplicationInstanceSecurityConfiguration",
			"UpdateApplicationInstanceServiceProviderConfiguration", "UpdateSSOConfiguration",
		},
	},
}

// ssoTagged are the objects that the tag calls take and that have no identity.
var ssoTagged = kinds("request.resourceArn", "permission sets and instances have no identity", "permissionSet/", "instance/")
