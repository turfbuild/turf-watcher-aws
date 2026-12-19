package service

import "testing"

// The calls of a capture that created, changed and destroyed one object of
// each kind, with the Terraform provider and by hand.
func TestCloudWatchEvents(t *testing.T) {
	testEvents(t, monitoring, map[string]string{
		"DeleteAlarms": lines(
			"cloudwatch_composite_alarm alarm_name=example-composite",
			"cloudwatch_metric_alarm alarm_name=example-composite",
		),
		"DeleteDashboards": "cloudwatch_dashboard dashboard_name=example-dash",
		"DisableAlarmActions": lines(
			"cloudwatch_composite_alarm alarm_name=example-alarm",
			"cloudwatch_composite_alarm alarm_name=example-composite",
			"cloudwatch_metric_alarm alarm_name=example-alarm",
			"cloudwatch_metric_alarm alarm_name=example-composite",
		),
		"PutCompositeAlarm": "cloudwatch_composite_alarm alarm_name=example-composite",
		"PutDashboard":      "cloudwatch_dashboard dashboard_name=example-dash",
		"PutMetricAlarm":    "cloudwatch_metric_alarm alarm_name=example-alarm",
		"TagResource": lines(
			"cloudwatch_composite_alarm alarm_name=example-alarm",
			"cloudwatch_metric_alarm alarm_name=example-alarm",
		),
		"UntagResource": lines(
			"cloudwatch_composite_alarm alarm_name=example-alarm",
			"cloudwatch_metric_alarm alarm_name=example-alarm",
		),
	})
}

func TestCloudWatchModel(t *testing.T) {
	const arn = "arn:aws:cloudwatch:us-west-2:111122223333:"
	testModelled(t, monitoring, []modelled{
		{"PutMetricAlarm", `{"alarmName":"cpu-high","metricName":"CPUUtilization"}`, "", "cloudwatch_metric_alarm alarm_name=cpu-high"},
		{"PutCompositeAlarm", `{"alarmName":"site-down"}`, "", "cloudwatch_composite_alarm alarm_name=site-down"},
		// A metric alarm and a composite one cannot have one name.
		{"DeleteAlarms", `{"alarmNames":["cpu-high","site-down"]}`, "", lines(
			"cloudwatch_composite_alarm alarm_name=cpu-high", "cloudwatch_composite_alarm alarm_name=site-down",
			"cloudwatch_metric_alarm alarm_name=cpu-high", "cloudwatch_metric_alarm alarm_name=site-down",
		)},
		{"DisableAlarmActions", `{"alarmNames":["cpu-high"]}`, "", lines(
			"cloudwatch_composite_alarm alarm_name=cpu-high", "cloudwatch_metric_alarm alarm_name=cpu-high",
		)},
		{"TagResource", `{"resourceARN":"` + arn + `alarm:cpu-high"}`, "", lines(
			"cloudwatch_composite_alarm alarm_name=cpu-high", "cloudwatch_metric_alarm alarm_name=cpu-high",
		)},
		{"TagResource", `{"resourceARN":"` + arn + `insight-rule/errors"}`, "", "cloudwatch_contributor_insight_rule rule_name=errors"},
		{"UntagResource", `{"resourceARN":"` + arn + `metric-stream/firehose"}`, "", "cloudwatch_metric_stream name=firehose"},
		{"TagResource", `{"resourceARN":"` + arn + `alarm-mute-rule:weekend"}`, "", "cloudwatch_alarm_mute_rule name=weekend"},
		{"PutAlarmMuteRule", `{"name":"weekend"}`, "", "cloudwatch_alarm_mute_rule name=weekend"},
		{"DeleteAlarmMuteRule", `{"alarmMuteRuleName":"weekend"}`, "", "cloudwatch_alarm_mute_rule name=weekend"},
		{"EnableInsightRules", `{"ruleNames":["errors"]}`, "", "cloudwatch_contributor_insight_rule rule_name=errors"},
		{"PutManagedInsightRules", `{"managedRules":[{"resourceARN":"arn:aws:dynamodb:us-west-2:111122223333:table/t","templateName":"DynamoDBContributorInsights-PKThrottled"}]}`, "",
			"cloudwatch_contributor_managed_insight_rule resource_arn=arn:aws:dynamodb:us-west-2:111122223333:table/t template_name=DynamoDBContributorInsights-PKThrottled"},
		// Each element of the list is one rule, and the two are not mixed.
		{"PutManagedInsightRules", `{"managedRules":[{"resourceARN":"arn:aws:dynamodb:us-west-2:111122223333:table/a","templateName":"T1"},` +
			`{"resourceARN":"arn:aws:dynamodb:us-west-2:111122223333:table/b","templateName":"T2"}]}`, "", lines(
			"cloudwatch_contributor_managed_insight_rule resource_arn=arn:aws:dynamodb:us-west-2:111122223333:table/a template_name=T1",
			"cloudwatch_contributor_managed_insight_rule resource_arn=arn:aws:dynamodb:us-west-2:111122223333:table/b template_name=T2",
		)},
		{"PutManagedInsightRules", `{"managedRules":[]}`, "", "unnamed"},
		{"DeleteDashboards", `{"dashboardNames":["ops"]}`, "", "cloudwatch_dashboard dashboard_name=ops"},
		{"StopMetricStreams", `{"names":["firehose"]}`, "", "cloudwatch_metric_stream name=firehose"},
		{"UpdateOTelEnrichment", `{}`, "", "cloudwatch_otel_enrichment"},
		{"DeleteResourceMetricsConfiguration", `{"resourceArn":"arn:aws:ec2:us-west-2:111122223333:instance/i-1"}`, "",
			"cloudwatch_resource_metrics_configuration resource_arn=arn:aws:ec2:us-west-2:111122223333:instance/i-1"},
		{"PutMetricData", `{"namespace":"app"}`, "", "ignored"},
		{"SetAlarmState", `{"alarmName":"cpu-high"}`, "", "ignored"},
	})
}
