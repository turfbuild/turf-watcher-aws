package service

// IAM is global: its calls are recorded in the partition's global region, and
// its identities name no region.
var iam = Service{
	Source: "iam.amazonaws.com",
	Global: true,

	Rules: []Rule{
		{
			// The provider also reads a role's inline and attached policies, into
			// inline_policy and managed_policy_arns.
			Type:     "aws_iam_role",
			Identity: Fields{"name": {{"request.roleName", ""}}},
			Calls: []string{
				"AttachRolePolicy", "CreateRole", "DeleteRole", "DeleteRolePermissionsBoundary", "DeleteRolePolicy", "DetachRolePolicy",
				"PutRolePermissionsBoundary", "PutRolePolicy", "TagRole", "UntagRole", "UpdateAssumeRolePolicy", "UpdateRole", "UpdateRoleDescription",
			},
			Seen: []string{
				"AttachRolePolicy", "CreateRole", "DeleteRole", "DeleteRolePolicy", "DetachRolePolicy", "PutRolePolicy", "UpdateAssumeRolePolicy",
			},
		},
		{
			// It makes a role from a template.
			Type:     "aws_iam_role",
			Identity: Fields{"name": {{"response.role.roleName", ""}}},
			Calls:    []string{"AcquireRole"},
		},
		{
			Type:     "aws_iam_service_linked_role",
			Identity: Fields{"name": {{"response.role.roleName", ""}}},
			Calls:    []string{"CreateServiceLinkedRole"},
		},
		{
			Type:     "aws_iam_service_linked_role",
			Identity: Fields{"name": {{"request.roleName", ""}}},
			Calls:    []string{"DeleteServiceLinkedRole", "TagRole", "UntagRole", "UpdateRole", "UpdateRoleDescription"},
		},
		{
			Type: "aws_iam_role_policy",
			Identity: Fields{
				"role": {{"request.roleName", ""}},
				"name": {{"request.policyName", ""}},
			},
			Calls: []string{"DeleteRolePolicy", "PutRolePolicy"},
			Seen:  []string{"DeleteRolePolicy", "PutRolePolicy"},
		},
		{
			Type: "aws_iam_role_policy_attachment",
			Identity: Fields{
				"role":       {{"request.roleName", ""}},
				"policy_arn": {{"request.policyArn", ""}},
			},
			Calls: []string{"AttachRolePolicy", "DetachRolePolicy"},
			Seen:  []string{"AttachRolePolicy", "DetachRolePolicy"},
		},
		{
			Type:     "aws_iam_user",
			Identity: Fields{"name": {{"request.userName", ""}}},
			Calls: []string{
				"CreateUser", "DeleteUser", "DeleteUserPermissionsBoundary", "PutUserPermissionsBoundary", "TagUser", "UntagUser", "UpdateUser",
			},
			Seen: []string{"CreateUser"},
		},
		{
			Type: "aws_iam_user_policy",
			Identity: Fields{
				"user": {{"request.userName", ""}},
				"name": {{"request.policyName", ""}},
			},
			Calls: []string{"DeleteUserPolicy", "PutUserPolicy"},
			// It can rename the user.
			GoesWith: []string{"UpdateUser"},
			Seen:     []string{"PutUserPolicy"},
		},
		{
			Type: "aws_iam_user_policy_attachment",
			Identity: Fields{
				"user":       {{"request.userName", ""}},
				"policy_arn": {{"request.policyArn", ""}},
			},
			Calls:    []string{"AttachUserPolicy", "DetachUserPolicy"},
			GoesWith: []string{"UpdateUser"},
		},
		{
			Type:     "aws_iam_access_key",
			Identity: Fields{"id": {{"response.accessKey.accessKeyId", ""}}},
			Calls:    []string{"CreateAccessKey"},
		},
		{
			Type:     "aws_iam_access_key",
			Identity: Fields{"id": {{"request.accessKeyId", ""}}},
			Calls:    []string{"DeleteAccessKey", "UpdateAccessKey"},
		},
		{
			Type:     "aws_iam_group",
			Identity: Fields{"name": {{"request.groupName", ""}}},
			Calls:    []string{"CreateGroup", "DeleteGroup", "UpdateGroup"},
		},
		{
			Type: "aws_iam_group_policy_attachment",
			Identity: Fields{
				"group":      {{"request.groupName", ""}},
				"policy_arn": {{"request.policyArn", ""}},
			},
			Calls: []string{"AttachGroupPolicy", "DetachGroupPolicy"},
			// It can rename the group.
			GoesWith: []string{"UpdateGroup"},
		},
		{
			Type:     "aws_iam_policy",
			Identity: Fields{"arn": {{"response.policy.arn", ""}}},
			Calls:    []string{"CreatePolicy"},
		},
		{
			Type:     "aws_iam_policy",
			Identity: Fields{"arn": {{"request.policyArn", ""}}},
			Calls:    []string{"CreatePolicyVersion", "DeletePolicy", "DeletePolicyVersion", "SetDefaultPolicyVersion", "TagPolicy", "UntagPolicy"},
		},
		{
			// It holds every attachment of one policy in the account.
			Type:     "aws_iam_policy_attachment",
			Identity: Fields{"policy_arn": {{"request.policyArn", ""}}},
			Calls: []string{
				"AttachGroupPolicy", "AttachRolePolicy", "AttachUserPolicy", "DetachGroupPolicy", "DetachRolePolicy", "DetachUserPolicy",
			},
			Seen: []string{"AttachRolePolicy", "DetachRolePolicy"},
		},
		{
			Type:     "aws_iam_instance_profile",
			Identity: Fields{"name": {{"request.instanceProfileName", ""}}},
			Calls: []string{
				"AddRoleToInstanceProfile", "CreateInstanceProfile", "DeleteInstanceProfile", "RemoveRoleFromInstanceProfile",
				"TagInstanceProfile", "UntagInstanceProfile",
			},
		},
		{
			Type:     "aws_iam_openid_connect_provider",
			Identity: Fields{"arn": {{"response.openIDConnectProviderArn", ""}}},
			Calls:    []string{"CreateOpenIDConnectProvider"},
			Seen:     []string{"CreateOpenIDConnectProvider"},
		},
		{
			Type:     "aws_iam_openid_connect_provider",
			Identity: Fields{"arn": {{"request.openIDConnectProviderArn", ""}}},
			Calls: []string{
				"AddClientIDToOpenIDConnectProvider", "DeleteOpenIDConnectProvider", "RemoveClientIDFromOpenIDConnectProvider",
				"TagOpenIDConnectProvider", "UntagOpenIDConnectProvider", "UpdateOpenIDConnectProviderThumbprint",
			},
			Seen: []string{"AddClientIDToOpenIDConnectProvider", "DeleteOpenIDConnectProvider", "RemoveClientIDFromOpenIDConnectProvider"},
		},
		{
			Type:     "aws_iam_saml_provider",
			Identity: Fields{"arn": {{"response.samlProviderArn", ""}}},
			Calls:    []string{"CreateSAMLProvider"},
		},
		{
			Type:     "aws_iam_saml_provider",
			Identity: Fields{"arn": {{"request.samlProviderArn", ""}}},
			Calls:    []string{"DeleteSAMLProvider", "TagSAMLProvider", "UntagSAMLProvider", "UpdateSAMLProvider"},
		},
		{
			// One in each account.
			Type:     "aws_iam_outbound_web_identity_federation",
			Identity: Fields{},
			Calls:    []string{"DisableOutboundWebIdentityFederation", "EnableOutboundWebIdentityFederation"},
		},
	},

	Identities: map[string]Fields{
		"aws_iam_service_linked_role": {"name": {{"arn", RoleOfARN}}},
	},

	NotMapped: map[string][]string{
		"aws_iam_openid_connect_provider has no identity propagation settings": {
			"UpdateOpenIDConnectProvider",
		},
		"no resource type manages it": {
			"AcceptDelegationRequest", "AssociateDelegationRequest", "CreateDelegationRequest",
			"CreateWorkloadIdentityProvider", "CreateWorkloadIdentityProviderOutboundSigner", "CreateWorkloadIdentityTemplate",
			"DeleteCloudFrontPublicKey", "DeleteWorkloadIdentityProvider", "DeleteWorkloadIdentityProviderOutboundSigner",
			"DeleteWorkloadIdentityProviderResourcePolicy", "DeleteWorkloadIdentityTemplate", "DeleteWorkloadIdentityTemplateAttestationPolicy",
			"DisableOrganizationLevelResources", "DisableWorkloadIdentityProviderOutboundSigner", "EnableOrganizationLevelResources",
			"EnableWorkloadIdentityProviderOutboundSigner", "PutAccountProperties", "PutWorkloadIdentityProviderResourcePolicy",
			"PutWorkloadIdentityTemplateAttestationPolicy", "RejectDelegationRequest", "SendDelegationToken",
			"TagWorkloadIdentityProvider", "TagWorkloadIdentityTemplate", "UntagWorkloadIdentityProvider",
			"UntagWorkloadIdentityTemplate", "UpdateAccountEmailAddress", "UpdateAccountName",
			"UpdateCloudFrontPublicKey", "UpdateDelegationRequest", "UpdateWorkloadIdentityProviderOutboundSigner",
			"UploadCloudFrontPublicKey",
		},
		"aws_iam_group_policy has no identity":     {"DeleteGroupPolicy", "PutGroupPolicy"},
		"aws_iam_group_membership has no identity": {"AddUserToGroup", "RemoveUserFromGroup"},
		"aws_iam_user_login_profile has no identity": {
			"ChangePassword", "CreateLoginProfile", "DeleteLoginProfile", "UpdateLoginProfile",
		},
		"aws_iam_user_ssh_key has no identity":        {"DeleteSSHPublicKey", "UpdateSSHPublicKey", "UploadSSHPublicKey"},
		"aws_iam_signing_certificate has no identity": {"DeleteSigningCertificate", "UpdateSigningCertificate", "UploadSigningCertificate"},
		"aws_iam_server_certificate has no identity": {
			"DeleteServerCertificate", "TagServerCertificate", "UntagServerCertificate", "UpdateServerCertificate", "UploadServerCertificate",
		},
		"aws_iam_service_specific_credential has no identity": {
			"CreateServiceSpecificCredential", "DeleteServiceSpecificCredential", "ResetServiceSpecificCredential", "UpdateServiceSpecificCredential",
		},
		"aws_iam_virtual_mfa_device has no identity": {
			"CreateVirtualMFADevice", "DeactivateMFADevice", "DeleteVirtualMFADevice", "EnableMFADevice", "ResyncMFADevice", "TagMFADevice", "UntagMFADevice",
		},
		"aws_iam_account_alias has no identity":           {"CreateAccountAlias", "DeleteAccountAlias"},
		"aws_iam_account_password_policy has no identity": {"DeleteAccountPasswordPolicy", "UpdateAccountPasswordPolicy"},
		"aws_iam_security_token_service_preferences has no identity": {
			"SetSTSRegionalEndpointStatus", "SetSecurityTokenServicePreferences",
		},
		"aws_iam_organizations_features has no identity": {
			"DisableOrganizationsRootCredentialsManagement", "DisableOrganizationsRootSessions", "EnableOrganizationsRootCredentialsManagement",
			"EnableOrganizationsRootSessions",
		},
	},
	Ignored: map[string][]string{
		"it is a permission and not a call": {"PassWorkloadIdentityTemplate"},
	},
}
