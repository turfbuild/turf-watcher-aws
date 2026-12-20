package service

import "testing"

func TestOrganizationsModel(t *testing.T) {
	testModelled(t, organizations, []modelled{
		// An account is named once it is made.
		{"CreateAccount", `{"email":"a@example.com","accountName":"dev"}`, `{"createAccountStatus":{"id":"car-1","state":"SUCCEEDED","accountId":"444455556666"}}`,
			"organizations_account id=444455556666"},
		{"CreateAccount", `{"email":"a@example.com","accountName":"dev"}`, `{"createAccountStatus":{"id":"car-1","state":"IN_PROGRESS"}}`, "unnamed"},
		{"MoveAccount", `{"accountId":"444455556666","sourceParentId":"r-ab12","destinationParentId":"ou-ab12-cd34"}`, "", "organizations_account id=444455556666"},
		{"CloseAccount", `{"accountId":"444455556666"}`, "", "organizations_account id=444455556666"},
		// Removing an account detaches its policies.
		{"RemoveAccountFromOrganization", `{"accountId":"444455556666"}`, "", lines(
			"organizations_account id=444455556666", "+organizations_policy_attachment target_id=444455556666",
		)},
		// The tag calls take every kind of ID.
		{"TagResource", `{"resourceId":"444455556666","tags":[{"key":"a","value":"b"}]}`, "", "organizations_account id=444455556666"},
		{"TagResource", `{"resourceId":"ou-ab12-cd34","tags":[]}`, "", "organizations_organizational_unit id=ou-ab12-cd34"},
		{"UntagResource", `{"resourceId":"p-0123abcd","tagKeys":["a"]}`, "", "organizations_policy id=p-0123abcd"},
		{"UntagResource", `{"resourceId":"rp-0123abcd","tagKeys":["a"]}`, "", "unnamed"},
		{"TagResource", `{"resourceId":"r-ab12"}`, "", "unnamed"},
		// The organization of the account.
		{"CreateOrganization", `{"featureSet":"ALL"}`, `{"organization":{"id":"o-0123456789"}}`, "organizations_organization"},
		{"DeleteOrganization", "", "", "organizations_organization"},
		{"EnablePolicyType", `{"rootId":"r-ab12","policyType":"SERVICE_CONTROL_POLICY"}`, "", "organizations_organization"},
		{"EnableAWSServiceAccess", `{"servicePrincipal":"sso.amazonaws.com"}`, "", lines(
			"organizations_aws_service_access service_principal=sso.amazonaws.com", "organizations_organization",
		)},
		{"RegisterDelegatedAdministrator", `{"accountId":"444455556666","servicePrincipal":"sso.amazonaws.com"}`, "",
			"organizations_delegated_administrator delegated_account_id=444455556666 service_principal=sso.amazonaws.com"},
		{"CreateOrganizationalUnit", `{"parentId":"r-ab12","name":"dev"}`, `{"organizationalUnit":{"id":"ou-ab12-cd34"}}`, "organizations_organizational_unit id=ou-ab12-cd34"},
		{"DeleteOrganizationalUnit", `{"organizationalUnitId":"ou-ab12-cd34"}`, "", lines(
			"organizations_organizational_unit id=ou-ab12-cd34", "+organizations_policy_attachment target_id=ou-ab12-cd34",
		)},
		{"CreatePolicy", `{"name":"deny","type":"SERVICE_CONTROL_POLICY","content":"{}"}`, `{"policy":{"policySummary":{"id":"p-0123abcd"}}}`,
			"organizations_policy id=p-0123abcd"},
		{"UpdatePolicy", `{"policyId":"p-0123abcd","content":"{}"}`, "", "organizations_policy id=p-0123abcd"},
		{"AttachPolicy", `{"policyId":"p-0123abcd","targetId":"ou-ab12-cd34"}`, "", "organizations_policy_attachment policy_id=p-0123abcd target_id=ou-ab12-cd34"},
		{"DetachPolicy", `{"policyId":"p-0123abcd","targetId":"444455556666"}`, "", "organizations_policy_attachment policy_id=p-0123abcd target_id=444455556666"},
		// The organization's one resource policy, as the provider deletes it.
		{"PutResourcePolicy", `{"content":"{}"}`, `{"resourcePolicy":{"resourcePolicySummary":{"id":"rp-0123abcd"}}}`, "organizations_resource_policy"},
		{"DeleteResourcePolicy", "", "", "organizations_resource_policy"},
		{"InviteAccountToOrganization", `{"target":{"id":"444455556666","type":"ACCOUNT"}}`, "", "not_mapped"},
	})
}

// An organization is compared by its account, and its ID is not read.
func TestOrganizationsIdentity(t *testing.T) {
	if got := Default.Identity("aws_organizations_organization", map[string]any{"id": "o-0123456789"}); len(got) != 0 {
		t.Errorf("%v", got)
	}
	if !Default.Global("aws_organizations_account") {
		t.Error("not global")
	}
}
