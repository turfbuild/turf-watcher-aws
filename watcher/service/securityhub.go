package service

// Security Hub names most of what it has by its ARN, of the form kind/id:
// automation-rule/, automation-rulev2/, aggregatorv2/, configuration-policy/,
// connectorv2/, hubv2/. A configuration policy is named by its ID or its ARN,
// and a connector by its ID. An account and region have one hub, which the
// calls to disable it name in no way: its identity is compared by its account
// and region alone, and its tags are not matched. A product subscription's
// ARN names its product, so its identity is compared by that ARN alone. The
// first kind of hub, and the invitations of members, have no identity.
var securityhub = Service{
	Source: "securityhub.amazonaws.com",

	Rules: []Rule{
		{
			Type:     "aws_securityhub_account_v2",
			Identity: Fields{},
			Calls:    []string{"DisableSecurityHubV2", "EnableSecurityHubV2", "UpdateSecurityHubV2"},
		},
		{
			Type:     "aws_securityhub_action_target",
			Identity: Fields{"arn": {{"response.actionTargetArn", ""}}},
			Calls:    []string{"CreateActionTarget"},
		},
		{
			Type:     "aws_securityhub_action_target",
			Identity: Fields{"arn": {{"request.actionTargetArn", ""}}},
			Calls:    []string{"DeleteActionTarget", "UpdateActionTarget"},
		},
		{
			Type:     "aws_securityhub_aggregator_v2",
			Identity: Fields{"arn": {{"response.aggregatorV2Arn", ""}}},
			Calls:    []string{"CreateAggregatorV2"},
		},
		{
			Type:     "aws_securityhub_aggregator_v2",
			Identity: Fields{"arn": {{"request.aggregatorV2Arn", ""}}},
			Calls:    []string{"DeleteAggregatorV2", "UpdateAggregatorV2"},
		},
		{
			Type:     "aws_securityhub_aggregator_v2",
			Identity: Fields{"arn": {{"request.resourceArn", SecurityHubAggregatorV2ARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_securityhub_automation_rule",
			Identity: Fields{"arn": {{"response.ruleArn", ""}}},
			Calls:    []string{"CreateAutomationRule"},
		},
		{
			Type:     "aws_securityhub_automation_rule",
			Identity: Fields{"arn": {{"request.automationRulesArns[]", ""}}},
			Calls:    []string{"BatchDeleteAutomationRules"},
		},
		{
			Type:     "aws_securityhub_automation_rule",
			Identity: Fields{"arn": {{"request.updateAutomationRulesRequestItems[].ruleArn", ""}}},
			Calls:    []string{"BatchUpdateAutomationRules"},
		},
		{
			Type:     "aws_securityhub_automation_rule",
			Identity: Fields{"arn": {{"request.resourceArn", SecurityHubAutomationRuleARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_securityhub_automation_rule_v2",
			Identity: Fields{"arn": {{"response.ruleArn", ""}}},
			Calls:    []string{"CreateAutomationRuleV2"},
		},
		{
			Type:     "aws_securityhub_automation_rule_v2",
			Identity: Fields{"arn": {{"request.identifier", ""}}},
			Calls:    []string{"DeleteAutomationRuleV2", "UpdateAutomationRuleV2"},
		},
		{
			Type:     "aws_securityhub_automation_rule_v2",
			Identity: Fields{"arn": {{"request.resourceArn", SecurityHubAutomationRuleV2ARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_securityhub_configuration_policy",
			Identity: Fields{"id": {{"response.id", ""}}},
			Calls:    []string{"CreateConfigurationPolicy"},
		},
		{
			Type:     "aws_securityhub_configuration_policy",
			Identity: Fields{"id": {{"request.identifier", SecurityHubConfigurationPolicy}}},
			Calls:    []string{"DeleteConfigurationPolicy", "UpdateConfigurationPolicy"},
		},
		{
			Type:     "aws_securityhub_configuration_policy",
			Identity: Fields{"id": {{"request.resourceArn", SecurityHubConfigurationPolicyOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type: "aws_securityhub_configuration_policy_association",
			Identity: Fields{"target_id": {
				{"request.target.accountId", ""}, {"request.target.organizationalUnitId", ""}, {"request.target.rootId", ""},
			}},
			Calls: []string{"StartConfigurationPolicyAssociation", "StartConfigurationPolicyDisassociation"},
		},
		{
			Type:     "aws_securityhub_connector_v2",
			Identity: Fields{"connector_id": {{"response.connectorId", ""}}},
			Calls:    []string{"CreateConnectorV2"},
		},
		{
			Type:     "aws_securityhub_connector_v2",
			Identity: Fields{"connector_id": {{"request.connectorId", ""}}},
			Calls:    []string{"DeleteConnectorV2", "UpdateConnectorV2"},
		},
		{
			Type:     "aws_securityhub_connector_v2",
			Identity: Fields{"connector_id": {{"request.resourceArn", SecurityHubConnectorV2OfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_securityhub_feature_v2",
			Identity: Fields{"feature_name": {{"request.featureName", ""}}},
			Calls:    []string{"DisableSecurityHubFeatureV2", "EnableSecurityHubFeatureV2"},
		},
		{
			Type:     "aws_securityhub_finding_aggregator",
			Identity: Fields{"arn": {{"response.findingAggregatorArn", ""}}},
			Calls:    []string{"CreateFindingAggregator"},
		},
		{
			Type:     "aws_securityhub_finding_aggregator",
			Identity: Fields{"arn": {{"request.findingAggregatorArn", ""}}},
			Calls:    []string{"DeleteFindingAggregator", "UpdateFindingAggregator"},
		},
		{
			Type:     "aws_securityhub_insight",
			Identity: Fields{"arn": {{"response.insightArn", ""}}},
			Calls:    []string{"CreateInsight"},
		},
		{
			Type:     "aws_securityhub_insight",
			Identity: Fields{"arn": {{"request.insightArn", ""}}},
			Calls:    []string{"DeleteInsight", "UpdateInsight"},
		},
		{
			Type:     "aws_securityhub_member",
			Identity: Fields{"member_account_id": {{"request.accountDetails[].accountId", ""}}},
			Calls:    []string{"CreateMembers"},
		},
		{
			Type:     "aws_securityhub_member",
			Identity: Fields{"member_account_id": {{"request.accountIds[]", ""}}},
			Calls:    []string{"DeleteMembers", "DisassociateMembers", "InviteMembers"},
		},
		{
			Type:     "aws_securityhub_organization_admin_account",
			Identity: Fields{"admin_account_id": {{"request.adminAccountId", ""}}},
			Calls:    []string{"DisableOrganizationAdminAccount", "EnableOrganizationAdminAccount"},
		},
		{
			Type:     "aws_securityhub_product_subscription",
			Identity: Fields{"arn": {{"response.productSubscriptionArn", ""}}},
			Calls:    []string{"EnableImportFindingsForProduct"},
		},
		{
			Type:     "aws_securityhub_product_subscription",
			Identity: Fields{"arn": {{"request.productSubscriptionArn", ""}}},
			Calls:    []string{"DisableImportFindingsForProduct"},
		},
		{
			Type:     "aws_securityhub_standards_control",
			Identity: Fields{"standards_control_arn": {{"request.standardsControlArn", ""}}},
			Calls:    []string{"UpdateStandardsControl"},
		},
		{
			Type: "aws_securityhub_standards_control_association",
			Identity: Fields{
				"security_control_id": {{"request.standardsControlAssociationUpdates[].securityControlId", ""}},
				"standards_arn":       {{"request.standardsControlAssociationUpdates[].standardsArn", ""}},
			},
			Calls: []string{"BatchUpdateStandardsControlAssociations"},
		},
		{
			Type:     "aws_securityhub_standards_subscription",
			Identity: Fields{"arn": {{"response.standardsSubscriptions[].standardsSubscriptionArn", ""}}},
			Calls:    []string{"BatchEnableStandards"},
		},
		{
			Type:     "aws_securityhub_standards_subscription",
			Identity: Fields{"arn": {{"request.standardsSubscriptionArns[]", ""}}},
			Calls:    []string{"BatchDisableStandards"},
		},
	},
	Identities: map[string]Fields{
		"aws_securityhub_account_v2":           {},
		"aws_securityhub_product_subscription": {"arn": {{"arn", ""}}},
	},
	Unnamed: map[string][]Form{
		"TagResource":   securityhubTagged,
		"UntagResource": securityhubTagged,
	},

	NotMapped: map[string][]string{
		"aws_securityhub_account has no identity": {"DisableSecurityHub", "EnableSecurityHub", "UpdateSecurityHubConfiguration"},
		"aws_securityhub_invite_accepter has no identity": {
			"AcceptAdministratorInvitation", "AcceptInvitation", "DeclineInvitations", "DeleteInvitations",
			"DisassociateFromAdministratorAccount", "DisassociateFromMasterAccount",
		},
		"aws_securityhub_organization_configuration has no identity": {"UpdateOrganizationConfiguration"},
		"no resource type manages a connector of the first kind, or a security control's parameters": {
			"CreateConnector", "DeleteConnector", "UpdateConnector", "UpdateSecurityControl",
		},
	},
	Ignored: map[string][]string{
		"it writes findings or tickets, or exports them, and configures nothing": {
			"BatchImportFindings", "BatchUpdateFindings", "BatchUpdateFindingsV2", "CancelExportJobV2", "CreateTicketV2",
			"GenerateRecommendedPolicyV2", "StartExportJobV2", "UpdateFindings",
		},
		"it is a permission and not a call": {
			"AllowVendedLogDeliveryForResource", "ConnectorRegistrationsV2", "CreateProviderDeployment", "CreateProviderTenant",
			"DeleteProviderDeployment", "DeleteProviderTenant", "PutCSPMOrganizationsImportStatus", "PutProviderParameters",
			"StartProviderDeployment", "UpdateProviderDeployment", "UpdateProviderTenant",
		},
	},
}

// securityhubTagged are the objects that the tag calls take and that no rule
// reads: a hub, which its identity does not name, and the first kind of hub
// and connector, which have no identity.
var securityhubTagged = kinds("request.resourceArn", "no rule reads it: a hub's identity is compared by its account and region",
	"hubv2/", "hub/", "connector/")
