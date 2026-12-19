package service

// CloudWatch records its calls as monitoring.amazonaws.com. Alarms, insight
// rules, dashboards and metric streams are named by their names, several to a
// call in the calls that delete or switch them, and by their ARNs in the tag
// calls. The IAM prefix cloudwatch also has the calls of CloudWatch's other
// APIs, which are not this one's.
var monitoring = Service{
	Source: "monitoring.amazonaws.com",

	Rules: []Rule{
		{
			Type:     "aws_cloudwatch_metric_alarm",
			Identity: Fields{"alarm_name": {{"request.alarmName", ""}}},
			Calls:    []string{"PutMetricAlarm"},
			Seen:     []string{"PutMetricAlarm"},
		},
		{
			Type:     "aws_cloudwatch_metric_alarm",
			Identity: Fields{"alarm_name": {{"request.alarmNames[]", ""}}},
			Calls:    []string{"DeleteAlarms", "DisableAlarmActions", "EnableAlarmActions"},
			Seen:     []string{"DeleteAlarms", "DisableAlarmActions"},
		},
		{
			Type:     "aws_cloudwatch_metric_alarm",
			Identity: Fields{"alarm_name": {{"request.resourceARN", AlarmOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_cloudwatch_composite_alarm",
			Identity: Fields{"alarm_name": {{"request.alarmName", ""}}},
			Calls:    []string{"PutCompositeAlarm"},
			Seen:     []string{"PutCompositeAlarm"},
		},
		{
			Type:     "aws_cloudwatch_composite_alarm",
			Identity: Fields{"alarm_name": {{"request.alarmNames[]", ""}}},
			Calls:    []string{"DeleteAlarms", "DisableAlarmActions", "EnableAlarmActions"},
			Seen:     []string{"DeleteAlarms", "DisableAlarmActions"},
		},
		{
			Type:     "aws_cloudwatch_composite_alarm",
			Identity: Fields{"alarm_name": {{"request.resourceARN", AlarmOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_cloudwatch_alarm_mute_rule",
			Identity: Fields{"name": {{"request.name", ""}}},
			Calls:    []string{"PutAlarmMuteRule"},
		},
		{
			Type:     "aws_cloudwatch_alarm_mute_rule",
			Identity: Fields{"name": {{"request.alarmMuteRuleName", ""}}},
			Calls:    []string{"DeleteAlarmMuteRule"},
		},
		{
			Type:     "aws_cloudwatch_alarm_mute_rule",
			Identity: Fields{"name": {{"request.resourceARN", AlarmMuteRuleOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_cloudwatch_contributor_insight_rule",
			Identity: Fields{"rule_name": {{"request.ruleName", ""}}},
			Calls:    []string{"PutInsightRule"},
		},
		{
			Type:     "aws_cloudwatch_contributor_insight_rule",
			Identity: Fields{"rule_name": {{"request.ruleNames[]", ""}}},
			Calls:    []string{"DeleteInsightRules", "DisableInsightRules", "EnableInsightRules"},
		},
		{
			Type:     "aws_cloudwatch_contributor_insight_rule",
			Identity: Fields{"rule_name": {{"request.resourceARN", InsightRuleOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"TagResource", "UntagResource"},
		},
		{
			Type: "aws_cloudwatch_contributor_managed_insight_rule",
			Identity: Fields{
				"resource_arn":  {{"request.managedRules[].resourceARN", ""}},
				"template_name": {{"request.managedRules[].templateName", ""}},
			},
			Calls: []string{"PutManagedInsightRules"},
		},
		{
			Type:     "aws_cloudwatch_dashboard",
			Identity: Fields{"dashboard_name": {{"request.dashboardName", ""}}},
			Calls:    []string{"PutDashboard"},
			Seen:     []string{"PutDashboard"},
		},
		{
			Type:     "aws_cloudwatch_dashboard",
			Identity: Fields{"dashboard_name": {{"request.dashboardNames[]", ""}}},
			Calls:    []string{"DeleteDashboards"},
			Seen:     []string{"DeleteDashboards"},
		},
		{
			Type:     "aws_cloudwatch_metric_stream",
			Identity: Fields{"name": {{"request.name", ""}}},
			Calls:    []string{"DeleteMetricStream", "PutMetricStream"},
		},
		{
			Type:     "aws_cloudwatch_metric_stream",
			Identity: Fields{"name": {{"request.names[]", ""}}},
			Calls:    []string{"StartMetricStreams", "StopMetricStreams"},
		},
		{
			Type:     "aws_cloudwatch_metric_stream",
			Identity: Fields{"name": {{"request.resourceARN", MetricStreamOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"TagResource", "UntagResource"},
		},
		{
			// A region has one, so the call alone names it.
			Type:     "aws_cloudwatch_otel_enrichment",
			Identity: Fields{},
			Calls:    []string{"StartOTelEnrichment", "StopOTelEnrichment", "UpdateOTelEnrichment"},
		},
		{
			Type:     "aws_cloudwatch_resource_metrics_configuration",
			Identity: Fields{"resource_arn": {{"request.resourceArn", ""}}},
			Calls: []string{
				"CreateResourceMetricsConfiguration", "DeleteResourceMetricsConfiguration", "UpdateResourceMetricsConfiguration",
			},
		},
	},

	NotMapped: map[string][]string{
		"no resource type manages an anomaly detector, a log alarm or a metric query definition": {
			"DeleteAnomalyDetector", "DeleteMetricDataQueryDefinition", "PutAnomalyDetector", "PutLogAlarm",
			"PutMetricDataQueryDefinition",
		},
		"it is a call of another of CloudWatch's APIs, which this one's model does not have": {
			"AssumeAccessProfile", "CallWithBearerToken", "CompleteExperimentRun", "CreateAccessGrant",
			"CreateAccessProfile", "CreateAlert", "CreateDomain", "CreateDomainAccessGrantForOrganization",
			"CreateDomainForOrganization", "CreateExperiment", "CreateIntegration", "CreateLookup",
			"CreateOmniAgentAsset", "CreateOmniDashboard", "CreateOmniSlo", "CreateOmniThread",
			"CreateOneTimeDeepLinkCode", "CreateProvisioningRolesForOrganization", "CreateServiceLevelObjective",
			"CreateSpace", "CreateView", "DeleteAccessGrant", "DeleteAccessProfile", "DeleteAlert", "DeleteDomain",
			"DeleteDomainAccessGrantForOrganization", "DeleteDomainForOrganization", "DeleteExperiment",
			"DeleteExperimentRun", "DeleteIntegration", "DeleteLookup", "DeleteOmniAgentAsset", "DeleteOmniDashboard",
			"DeleteOmniSlo", "DeleteOmniThread", "DeletePipelineRule", "DeleteServiceLevelObjective", "DeleteSpace",
			"DeleteView", "EnableTopologyDiscovery", "InvokeIntegration", "Link", "PutExperimentRunResults",
			"PutIntelligenceConfiguration", "PutPipelineRule", "PutProfileRecords", "QueryTraces", "SearchPrincipals",
			"StartExperimentRun", "StartOmniThreadSession", "StartTelemetryQuery", "StartTelemetryQuerySession",
			"StopExperimentRun", "StopTelemetryQuery", "StopTelemetryQuerySession", "SubmitAlarmFeedback",
			"SubmitFeedback", "UpdateAccessProfile", "UpdateAlert", "UpdateDomain", "UpdateDomainForOrganization",
			"UpdateExperiment", "UpdateIntegration", "UpdateLookup", "UpdateOmniAgentAsset", "UpdateOmniDashboard",
			"UpdateOmniSlo", "UpdateOmniThread", "UpdatePreferences", "UpdateServiceLevelObjective", "UpdateSpace",
			"UpdateView",
		},
	},
	Ignored: map[string][]string{
		"it sends data or sets an alarm's state for a while, and configures nothing": {"PutMetricData", "SetAlarmState"},
	},
}
