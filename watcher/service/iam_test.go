package service

import "testing"

func TestIAMEvents(t *testing.T) {
	testEvents(t, iam, map[string]string{
		"AddClientIDToOpenIDConnectProvider": "iam_openid_connect_provider arn=arn:aws:iam::111122223333:oidc-provider/issuer-example-b4be08.s3.us-west-2.amazonaws.com",
		"AttachRolePolicy": lines(
			"iam_policy_attachment policy_arn=arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole",
			"iam_role name=example-fleet-demo-exec-97964ca7a90076e5f5d5f4078d",
			"iam_role_policy_attachment policy_arn=arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole role=example-fleet-demo-exec-97964ca7a90076e5f5d5f4078d",
		),
		// The answer was taken out of this event, and the key is in the answer.
		"CreateAccessKey":             "unnamed",
		"CreateOpenIDConnectProvider": "iam_openid_connect_provider arn=arn:aws:iam::111122223333:oidc-provider/token.actions.githubusercontent.com",
		"CreateRole":                  "iam_role name=example-settings",
		"CreateUser":                  "iam_user name=example-deployer",
		"DeleteOpenIDConnectProvider": "iam_openid_connect_provider arn=arn:aws:iam::111122223333:oidc-provider/issuer-example-f92a05.s3.us-west-2.amazonaws.com",
		"DeleteRole":                  "iam_role name=example-settings",
		"DeleteRolePolicy": lines(
			"iam_role name=example-settings",
			"iam_role_policy name=parameters role=example-settings",
		),
		"DetachRolePolicy": lines(
			"iam_policy_attachment policy_arn=arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole",
			"iam_role name=example-fleet-prod-exec-66a0a0688f7f789fb326915260",
			"iam_role_policy_attachment policy_arn=arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole role=example-fleet-prod-exec-66a0a0688f7f789fb326915260",
		),
		"PutRolePolicy": lines(
			"iam_role name=example-pipelines-production",
			"iam_role_policy name=example-policy-production role=example-pipelines-production",
		),
		"PutUserPolicy": "iam_user_policy name=example-fleet-fleet user=example-deployer",
		"RemoveClientIDFromOpenIDConnectProvider": "iam_openid_connect_provider arn=arn:aws:iam::111122223333:oidc-provider/issuer-example-b4be08.s3.us-west-2.amazonaws.com",
		"UpdateAssumeRolePolicy":                  "iam_role name=example-pipelines-staging",
	})
}

func TestIAMModel(t *testing.T) {
	testModelled(t, iam, []modelled{
		{"CreateAccessKey", `{"userName":"ada"}`, `{"accessKey":{"accessKeyId":"AKIAIOSFODNN7EXAMPLE","userName":"ada"}}`, "iam_access_key id=AKIAIOSFODNN7EXAMPLE"},
		{"UpdateAccessKey", `{"userName":"ada","accessKeyId":"AKIAIOSFODNN7EXAMPLE"}`, "", "iam_access_key id=AKIAIOSFODNN7EXAMPLE"},
		{"CreateServiceLinkedRole", `{"aWSServiceName":"ecs.amazonaws.com"}`, `{"role":{"roleName":"AWSServiceRoleForECS"}}`, "iam_service_linked_role name=AWSServiceRoleForECS"},
		{"TagRole", `{"roleName":"deployer"}`, "", lines("iam_role name=deployer", "iam_service_linked_role name=deployer")},
		{"AcquireRole", `{"templateArn":"arn:aws:iam::aws:role-template/t"}`, `{"role":{"roleName":"made"}}`, "iam_role name=made"},
		{"UpdateUser", `{"userName":"ada","newUserName":"grace"}`, "", lines("iam_user name=ada", "+iam_user_policy user=ada", "+iam_user_policy_attachment user=ada")},
		{"DetachUserPolicy", `{"userName":"ada","policyArn":"arn:aws:iam::aws:policy/P"}`, "", lines(
			"iam_policy_attachment policy_arn=arn:aws:iam::aws:policy/P", "iam_user_policy_attachment policy_arn=arn:aws:iam::aws:policy/P user=ada",
		)},
		{"UpdateGroup", `{"groupName":"ops"}`, "", lines("iam_group name=ops", "+iam_group_policy_attachment group=ops")},
		{"AttachGroupPolicy", `{"groupName":"ops","policyArn":"arn:aws:iam::aws:policy/P"}`, "", lines(
			"iam_policy_attachment policy_arn=arn:aws:iam::aws:policy/P", "iam_group_policy_attachment group=ops policy_arn=arn:aws:iam::aws:policy/P",
		)},
		{"CreatePolicy", `{"policyName":"p"}`, `{"policy":{"arn":"arn:aws:iam::111122223333:policy/p"}}`, "iam_policy arn=arn:aws:iam::111122223333:policy/p"},
		{"SetDefaultPolicyVersion", `{"policyArn":"arn:aws:iam::111122223333:policy/p","versionId":"v2"}`, "", "iam_policy arn=arn:aws:iam::111122223333:policy/p"},
		{"AddRoleToInstanceProfile", `{"instanceProfileName":"web","roleName":"web-role"}`, "", "iam_instance_profile name=web"},
		{"CreateSAMLProvider", `{"name":"okta"}`, `{"sAMLProviderArn":"arn:aws:iam::111122223333:saml-provider/okta"}`, "iam_saml_provider arn=arn:aws:iam::111122223333:saml-provider/okta"},
		{"UpdateSAMLProvider", `{"sAMLProviderArn":"arn:aws:iam::111122223333:saml-provider/okta"}`, "", "iam_saml_provider arn=arn:aws:iam::111122223333:saml-provider/okta"},
		{"EnableOutboundWebIdentityFederation", "", "", "iam_outbound_web_identity_federation"},
		{"PutGroupPolicy", `{"groupName":"ops"}`, "", "not_mapped"},
	})
}
