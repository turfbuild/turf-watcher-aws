package service

// Organizations records its calls in us-east-1, and its identities name no
// region. It names an account by its ID, an organizational unit by ou-…, a
// policy by p-… and the resource policy by rp-…; the tag calls take any of
// them by that ID, and roots too, which no resource type manages. An account
// is in one organization at a time, which has one resource policy, and the
// calls on either name neither: their identities are compared by their
// account alone, and the resource policy's tags are not matched. Removing an
// account from the
// organization, or deleting an organizational unit, detaches its policies.
// A new account is made after the call that asks for it, which names it
// only once it is done.
var organizations = Service{
	Source: "organizations.amazonaws.com",
	Global: true,
	// In the China partition its API signs for cn-northwest-1, and its calls
	// are recorded there, not in cn-north-1 as IAM's are.
	RecordedIn: map[string]string{"aws-cn": "cn-northwest-1"},

	Rules: []Rule{
		{
			Type:     "aws_organizations_account",
			Identity: Fields{"id": {{"response.createAccountStatus.accountId", ""}}},
			Calls:    []string{"CreateAccount", "CreateGovCloudAccount"},
		},
		{
			Type:     "aws_organizations_account",
			Identity: Fields{"id": {{"request.accountId", ""}}},
			Calls:    []string{"CloseAccount", "MoveAccount", "RemoveAccountFromOrganization"},
		},
		{
			Type:     "aws_organizations_account",
			Identity: Fields{"id": {{"request.resourceId", OrganizationsAccount}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_organizations_aws_service_access",
			Identity: Fields{"service_principal": {{"request.servicePrincipal", ""}}},
			Calls:    []string{"DisableAWSServiceAccess", "EnableAWSServiceAccess"},
		},
		{
			Type: "aws_organizations_delegated_administrator",
			Identity: Fields{
				"delegated_account_id": {{"request.accountId", ""}},
				"service_principal":    {{"request.servicePrincipal", ""}},
			},
			Calls: []string{"DeregisterDelegatedAdministrator", "RegisterDelegatedAdministrator"},
		},
		{
			// Its trusted services, policy types and feature set.
			Type:     "aws_organizations_organization",
			Identity: Fields{},
			Calls: []string{
				"CreateOrganization", "DeleteOrganization", "DisableAWSServiceAccess", "DisablePolicyType", "EnableAWSServiceAccess",
				"EnableAllFeatures", "EnablePolicyType",
			},
		},
		{
			Type:     "aws_organizations_organizational_unit",
			Identity: Fields{"id": {{"response.organizationalUnit.id", ""}}},
			Calls:    []string{"CreateOrganizationalUnit"},
		},
		{
			Type:     "aws_organizations_organizational_unit",
			Identity: Fields{"id": {{"request.organizationalUnitId", ""}}},
			Calls:    []string{"DeleteOrganizationalUnit", "UpdateOrganizationalUnit"},
		},
		{
			Type:     "aws_organizations_organizational_unit",
			Identity: Fields{"id": {{"request.resourceId", OrganizationsUnit}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_organizations_policy",
			Identity: Fields{"id": {{"response.policy.policySummary.id", ""}}},
			Calls:    []string{"CreatePolicy"},
		},
		{
			Type:     "aws_organizations_policy",
			Identity: Fields{"id": {{"request.policyId", ""}}},
			Calls:    []string{"DeletePolicy", "UpdatePolicy"},
		},
		{
			Type:     "aws_organizations_policy",
			Identity: Fields{"id": {{"request.resourceId", OrganizationsPolicy}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type: "aws_organizations_policy_attachment",
			Identity: Fields{
				"policy_id": {{"request.policyId", ""}},
				"target_id": {{"request.targetId", ""}},
			},
			Calls: []string{"AttachPolicy", "DetachPolicy"},
		},
		{
			Type:     "aws_organizations_policy_attachment",
			Identity: Fields{"target_id": {{"request.accountId", ""}, {"request.organizationalUnitId", ""}}},
			GoesWith: []string{"DeleteOrganizationalUnit", "RemoveAccountFromOrganization"},
		},
		{
			Type:     "aws_organizations_resource_policy",
			Identity: Fields{},
			Calls:    []string{"DeleteResourcePolicy", "PutResourcePolicy"},
		},
	},
	Identities: map[string]Fields{
		"aws_organizations_organization":    {},
		"aws_organizations_resource_policy": {},
	},
	Unnamed: map[string][]Form{
		"CreateAccount":         organizationsCreating,
		"CreateGovCloudAccount": organizationsCreating,
		"TagResource":           organizationsTagged,
		"UntagResource":         organizationsTagged,
	},

	NotMapped: map[string][]string{
		"no resource type manages a handshake or a responsibility transfer": {
			"AcceptHandshake", "CancelHandshake", "DeclineHandshake", "InviteAccountToOrganization",
			"InviteOrganizationToTransferResponsibility", "TerminateResponsibilityTransfer", "UpdateResponsibilityTransfer",
		},
		"a member account leaves by a call in its own history that names nothing": {"LeaveOrganization"},
	},
	Ignored: map[string][]string{
		"it sends a passcode, and configures nothing": {"ResendOneTimePasscode"},
	},
}

var (
	// organizationsCreating is a new account that is not made yet.
	organizationsCreating = []Form{{At: "response.createAccountStatus.state", Value: "IN_PROGRESS", Why: "the account is made after the call"}}
	// organizationsTagged are the objects that the tag calls take and that no
	// rule reads.
	organizationsTagged = []Form{
		{At: "request.resourceId", Prefix: "r-", Why: "no resource type manages a root"},
		{At: "request.resourceId", Prefix: "rp-", Why: "the resource policy's identity is compared by its account alone"},
	}
)
