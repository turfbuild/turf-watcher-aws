package service

import "testing"

func TestSecurityHubModel(t *testing.T) {
	const (
		arn      = "arn:aws:securityhub:us-west-2:111122223333:"
		rule     = arn + "automation-rule/a1b2"
		rule2    = arn + "automation-rulev2/c3d4"
		agg      = arn + "aggregatorv2/e5f6"
		policyID = "0b1c2d3e-4f50-6172-8394-a5b6c7d8e9f0"
		standard = "arn:aws:securityhub:us-west-2::standards/aws-foundational-security-best-practices/v/1.0.0"
		sub      = arn + "subscription/aws-foundational-security-best-practices/v/1.0.0"
		product  = arn + "product-subscription/aws/guardduty"
	)
	testModelled(t, securityhub, []modelled{
		// The hub of the account and region.
		{"EnableSecurityHubV2", `{"securityHubPlan":"x"}`, `{"hubV2Arn":"` + arn + `hubv2/h-1"}`, "securityhub_account_v2"},
		{"DisableSecurityHubV2", `{}`, "", "securityhub_account_v2"},
		{"TagResource", `{"resourceArn":"` + arn + `hubv2/h-1","tags":{"a":"b"}}`, "", "unnamed"},
		{"CreateActionTarget", `{"name":"n","description":"d","id":"send"}`, `{"actionTargetArn":"` + arn + `action/custom/send"}`,
			"securityhub_action_target arn=" + arn + "action/custom/send"},
		{"UpdateActionTarget", `{"actionTargetArn":"` + arn + `action/custom/send","name":"m"}`, "", "securityhub_action_target arn=" + arn + "action/custom/send"},
		{"CreateAggregatorV2", `{"regionLinkingMode":"ALL_REGIONS"}`, `{"aggregatorV2Arn":"` + agg + `"}`, "securityhub_aggregator_v2 arn=" + agg},
		{"UntagResource", `{"resourceArn":"` + agg + `","tagKeys":["a"]}`, "", "securityhub_aggregator_v2 arn=" + agg},
		{"CreateAutomationRule", `{"ruleName":"r","ruleOrder":1,"description":"d"}`, `{"ruleArn":"` + rule + `"}`, "securityhub_automation_rule arn=" + rule},
		{"BatchUpdateAutomationRules", `{"updateAutomationRulesRequestItems":[{"ruleArn":"` + rule + `","ruleStatus":"DISABLED"}]}`, "",
			"securityhub_automation_rule arn=" + rule},
		{"BatchDeleteAutomationRules", `{"automationRulesArns":["` + rule + `"]}`, "", "securityhub_automation_rule arn=" + rule},
		{"TagResource", `{"resourceArn":"` + rule + `","tags":{}}`, "", "securityhub_automation_rule arn=" + rule},
		{"UpdateAutomationRuleV2", `{"identifier":"` + rule2 + `","ruleStatus":"ENABLED"}`, "", "securityhub_automation_rule_v2 arn=" + rule2},
		{"TagResource", `{"resourceArn":"` + rule2 + `","tags":{}}`, "", "securityhub_automation_rule_v2 arn=" + rule2},
		// A configuration policy is named by its ID or its ARN.
		{"CreateConfigurationPolicy", `{"name":"p","configurationPolicy":{}}`, `{"id":"` + policyID + `","arn":"` + arn + `configuration-policy/` + policyID + `"}`,
			"securityhub_configuration_policy id=" + policyID},
		{"UpdateConfigurationPolicy", `{"identifier":"` + arn + `configuration-policy/` + policyID + `"}`, "", "securityhub_configuration_policy id=" + policyID},
		{"DeleteConfigurationPolicy", `{"identifier":"` + policyID + `"}`, "", "securityhub_configuration_policy id=" + policyID},
		{"StartConfigurationPolicyAssociation", `{"configurationPolicyIdentifier":"` + policyID + `","target":{"organizationalUnitId":"ou-ab12-cd34"}}`, "",
			"securityhub_configuration_policy_association target_id=ou-ab12-cd34"},
		{"StartConfigurationPolicyDisassociation", `{"configurationPolicyIdentifier":"SELF_MANAGED_SECURITY_HUB","target":{"accountId":"444455556666"}}`, "",
			"securityhub_configuration_policy_association target_id=444455556666"},
		{"CreateConnectorV2", `{"name":"jira"}`, `{"connectorArn":"` + arn + `connectorv2/k-1","connectorId":"k-1"}`, "securityhub_connector_v2 connector_id=k-1"},
		{"UpdateConnectorV2", `{"connectorId":"k-1"}`, "", "securityhub_connector_v2 connector_id=k-1"},
		{"TagResource", `{"resourceArn":"` + arn + `connectorv2/k-1","tags":{}}`, "", "securityhub_connector_v2 connector_id=k-1"},
		{"EnableSecurityHubFeatureV2", `{"featureName":"x"}`, "", "securityhub_feature_v2 feature_name=x"},
		{"UpdateFindingAggregator", `{"findingAggregatorArn":"` + arn + `finding-aggregator/f-1","regionLinkingMode":"ALL_REGIONS"}`, "",
			"securityhub_finding_aggregator arn=" + arn + "finding-aggregator/f-1"},
		{"DeleteInsight", `{"insightArn":"` + arn + `insight/111122223333/custom/i-1"}`, "", "securityhub_insight arn=" + arn + "insight/111122223333/custom/i-1"},
		{"CreateMembers", `{"accountDetails":[{"accountId":"444455556666"},{"accountId":"555566667777"}]}`, "", lines(
			"securityhub_member member_account_id=444455556666", "securityhub_member member_account_id=555566667777",
		)},
		{"DisassociateMembers", `{"accountIds":["444455556666"]}`, "", "securityhub_member member_account_id=444455556666"},
		{"EnableOrganizationAdminAccount", `{"adminAccountId":"444455556666"}`, "", "securityhub_organization_admin_account admin_account_id=444455556666"},
		{"EnableImportFindingsForProduct", `{"productArn":"arn:aws:securityhub:us-west-2::product/aws/guardduty"}`, `{"productSubscriptionArn":"` + product + `"}`,
			"securityhub_product_subscription arn=" + product},
		{"DisableImportFindingsForProduct", `{"productSubscriptionArn":"` + product + `"}`, "", "securityhub_product_subscription arn=" + product},
		{"UpdateStandardsControl", `{"standardsControlArn":"` + arn + `control/aws-foundational-security-best-practices/v/1.0.0/IAM.1","controlStatus":"DISABLED"}`, "",
			"securityhub_standards_control standards_control_arn=" + arn + "control/aws-foundational-security-best-practices/v/1.0.0/IAM.1"},
		// Each update is an association.
		{"BatchUpdateStandardsControlAssociations", `{"standardsControlAssociationUpdates":[{"standardsArn":"` + standard +
			`","securityControlId":"IAM.1","associationStatus":"DISABLED"},{"standardsArn":"` + standard + `","securityControlId":"S3.1","associationStatus":"ENABLED"}]}`, "", lines(
			"securityhub_standards_control_association security_control_id=IAM.1 standards_arn="+standard,
			"securityhub_standards_control_association security_control_id=S3.1 standards_arn="+standard,
		)},
		{"BatchEnableStandards", `{"standardsSubscriptionRequests":[{"standardsArn":"` + standard + `"}]}`,
			`{"standardsSubscriptions":[{"standardsSubscriptionArn":"` + sub + `","standardsArn":"` + standard + `"}]}`, "securityhub_standards_subscription arn=" + sub},
		{"BatchDisableStandards", `{"standardsSubscriptionArns":["` + sub + `"]}`, "", "securityhub_standards_subscription arn=" + sub},
		{"EnableSecurityHub", `{"enableDefaultStandards":false}`, "", "not_mapped"},
		{"BatchImportFindings", `{"findings":[]}`, "", "ignored"},
	})
}

// A hub is compared by its account and region, and a product subscription
// by its ARN alone.
func TestSecurityHubIdentity(t *testing.T) {
	if got := Default.Identity("aws_securityhub_account_v2", map[string]any{"arn": "arn:aws:securityhub:us-west-2:111122223333:hubv2/h-1"}); len(got) != 0 {
		t.Errorf("%v", got)
	}
	got := Default.Identity("aws_securityhub_product_subscription", map[string]any{
		"arn": "arn:aws:securityhub:us-west-2:111122223333:product-subscription/aws/guardduty", "product_arn": "arn:aws:securityhub:us-west-2::product/aws/guardduty",
	})
	if len(got) != 1 || got["arn"] == "" {
		t.Errorf("%v", got)
	}
}
