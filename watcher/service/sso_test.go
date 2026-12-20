package service

import "testing"

func TestIdentityCenterModel(t *testing.T) {
	const (
		instance    = "arn:aws:sso:::instance/ssoins-0123456789abcdef"
		set         = "arn:aws:sso:::permissionSet/ssoins-0123456789abcdef/ps-0123456789abcdef"
		application = "arn:aws:sso::111122223333:application/ssoins-0123456789abcdef/apl-0123456789abcdef"
		issuer      = "arn:aws:sso::111122223333:trustedTokenIssuer/ssoins-0123456789abcdef/tti-0123"
		policy      = "arn:aws:iam::aws:policy/ReadOnlyAccess"
		both        = "instance_arn=" + instance + " permission_set_arn=" + set
	)
	testModelled(t, sso, []modelled{
		{"CreateAccountAssignment", `{"instanceArn":"` + instance + `","targetId":"444455556666","targetType":"AWS_ACCOUNT","permissionSetArn":"` + set +
			`","principalType":"GROUP","principalId":"g-1"}`, "",
			"ssoadmin_account_assignment " + both + " principal_id=g-1 principal_type=GROUP target_id=444455556666 target_type=AWS_ACCOUNT"},
		{"AttachManagedPolicyToPermissionSet", `{"instanceArn":"` + instance + `","permissionSetArn":"` + set + `","managedPolicyArn":"` + policy + `"}`, "", lines(
			"ssoadmin_managed_policy_attachment "+both[:len("instance_arn=")+len(instance)]+" managed_policy_arn="+policy+" permission_set_arn="+set,
			"ssoadmin_managed_policy_attachments_exclusive "+both,
		)},
		{"DetachCustomerManagedPolicyReferenceFromPermissionSet", `{"instanceArn":"` + instance + `","permissionSetArn":"` + set +
			`","customerManagedPolicyReference":{"name":"p"}}`, "", "ssoadmin_customer_managed_policy_attachments_exclusive " + both},
		// Deleting a permission set takes its policies along.
		{"DeletePermissionSet", `{"instanceArn":"` + instance + `","permissionSetArn":"` + set + `"}`, "", lines(
			"ssoadmin_customer_managed_policy_attachments_exclusive "+both,
			"+ssoadmin_managed_policy_attachment "+both,
			"ssoadmin_managed_policy_attachments_exclusive "+both,
		)},
		{"CreateApplication", `{"instanceArn":"` + instance + `","name":"app"}`, `{"applicationArn":"` + application + `"}`, "ssoadmin_application arn=" + application},
		{"UpdateApplication", `{"applicationArn":"` + application + `","status":"DISABLED"}`, "", "ssoadmin_application arn=" + application},
		{"DeleteApplication", `{"applicationArn":"` + application + `"}`, "", lines(
			"ssoadmin_application arn="+application, "ssoadmin_application_assignment_configuration application_arn="+application,
		)},
		{"PutApplicationAssignmentConfiguration", `{"applicationArn":"` + application + `","assignmentRequired":true}`, "",
			"ssoadmin_application_assignment_configuration application_arn=" + application},
		{"AddRegion", `{"instanceArn":"` + instance + `","regionName":"eu-west-1"}`, "", "ssoadmin_region instance_arn=" + instance + " region_name=eu-west-1"},
		{"CreateTrustedTokenIssuer", `{"instanceArn":"` + instance + `","name":"t"}`, `{"trustedTokenIssuerArn":"` + issuer + `"}`, "ssoadmin_trusted_token_issuer arn=" + issuer},
		{"UpdateTrustedTokenIssuer", `{"trustedTokenIssuerArn":"` + issuer + `"}`, "", "ssoadmin_trusted_token_issuer arn=" + issuer},
		{"TagResource", `{"instanceArn":"` + instance + `","resourceArn":"` + application + `","tags":[]}`, "", "ssoadmin_application arn=" + application},
		{"UntagResource", `{"instanceArn":"` + instance + `","resourceArn":"` + issuer + `","tagKeys":["a"]}`, "", "ssoadmin_trusted_token_issuer arn=" + issuer},
		{"TagResource", `{"instanceArn":"` + instance + `","resourceArn":"` + set + `"}`, "", "unnamed"},
		{"CreatePermissionSet", `{"instanceArn":"` + instance + `","name":"ReadOnly"}`, "", "not_mapped"},
		{"ProvisionPermissionSet", `{"instanceArn":"` + instance + `","permissionSetArn":"` + set + `","targetType":"ALL_PROVISIONED_ACCOUNTS"}`, "", "ignored"},
	})
}
