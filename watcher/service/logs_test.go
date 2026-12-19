package service

import "testing"

func TestLogsEvents(t *testing.T) {
	testEvents(t, logs, map[string]string{
		"CreateLogGroup":         "cloudwatch_log_group name=/aws/lambda/example-fleet-prod-1",
		"CreateLogStream failed": "cloudwatch_log_stream log_group_name=/aws/lambda/example-fleet-prod-1 name=2026/11/20/[$LATEST]0a25ab0a6c5447d8811860fdceaf68f9",
		"CreateLogStream":        "cloudwatch_log_stream log_group_name=/aws/lambda/hello-prod-0 name=2026/12/09/[$LATEST]9f2da01dd79e4d2b9bd80e58bf3b42f8",
		"DeleteLogGroup": lines(
			"+cloudwatch_log_data_protection_policy log_group_name=/aws/lambda/example-fleet-prod-1",
			"+cloudwatch_log_index_policy log_group_name=/aws/lambda/example-fleet-prod-1",
			"+cloudwatch_log_metric_filter log_group_name=/aws/lambda/example-fleet-prod-1",
			"+cloudwatch_log_stream log_group_name=/aws/lambda/example-fleet-prod-1",
			"+cloudwatch_log_subscription_filter log_group_name=/aws/lambda/example-fleet-prod-1",
			"+cloudwatch_log_transformer log_group_name=/aws/lambda/example-fleet-prod-1",
			"cloudwatch_log_group name=/aws/lambda/example-fleet-prod-1",
		),
	})
}

func TestLogsModel(t *testing.T) {
	testModelled(t, logs, []modelled{
		{"PutRetentionPolicy", `{"logGroupName":"g","retentionInDays":7}`, "", "cloudwatch_log_group name=g"},
		{"PutLogGroupDeletionProtection", `{"logGroupIdentifier":"arn:aws:logs:us-west-2:111122223333:log-group:g"}`, "", "cloudwatch_log_group name=g"},
		{"AssociateKmsKey", `{"logGroupName":"g"}`, "", "cloudwatch_log_group name=g"},
		{"AssociateKmsKey", `{"resourceIdentifier":"arn:aws:logs:us-west-2:111122223333:log-group:g"}`, "", "cloudwatch_log_group name=g"},
		{"AssociateKmsKey", `{"resourceIdentifier":"arn:aws:logs:us-west-2:111122223333:query-result:*"}`, "", "unnamed"},
		{"TagResource", `{"resourceArn":"arn:aws:logs:us-west-2:111122223333:log-group:/aws/lambda/f:*"}`, "", "cloudwatch_log_group name=/aws/lambda/f"},
		{"TagResource", `{"resourceArn":"arn:aws:logs:us-west-2:111122223333:destination:d"}`, "", "cloudwatch_log_destination name=d"},
		{"TagResource", `{"resourceArn":"arn:aws:logs:us-west-2:111122223333:delivery:d"}`, "", "cloudwatch_log_delivery id=d"},
		{"TagResource", `{"resourceArn":"arn:aws:logs:us-west-2:111122223333:delivery-source:d"}`, "", "cloudwatch_log_delivery_source name=d"},
		{"UntagResource", `{"resourceArn":"arn:aws:logs:us-west-2:111122223333:delivery-destination:d"}`, "", "cloudwatch_log_delivery_destination name=d"},
		{"UntagResource", `{"resourceArn":"arn:aws:logs:us-west-2:111122223333:anomaly-detector:d"}`, "", "cloudwatch_log_anomaly_detector arn=arn:aws:logs:us-west-2:111122223333:anomaly-detector:d"},
		{"DeleteLogStream", `{"logGroupName":"g","logStreamName":"s"}`, "", "cloudwatch_log_stream log_group_name=g name=s"},
		{"PutMetricFilter", `{"logGroupName":"g","filterName":"f"}`, "", "cloudwatch_log_metric_filter log_group_name=g name=f"},
		{"DeleteSubscriptionFilter", `{"logGroupName":"g","filterName":"f"}`, "", "cloudwatch_log_subscription_filter log_group_name=g name=f"},
		{"PutDataProtectionPolicy", `{"logGroupIdentifier":"g"}`, "", "cloudwatch_log_data_protection_policy log_group_name=g"},
		{"PutIndexPolicy", `{"logGroupIdentifier":"arn:aws:logs:us-west-2:111122223333:log-group:g"}`, "", "cloudwatch_log_index_policy log_group_name=g"},
		{"DeleteTransformer", `{"logGroupIdentifier":"g"}`, "", "cloudwatch_log_transformer log_group_name=g"},
		{"PutAccountPolicy", `{"policyName":"p","policyType":"DATA_PROTECTION_POLICY"}`, "", "cloudwatch_log_account_policy policy_name=p policy_type=DATA_PROTECTION_POLICY"},
		{"PutResourcePolicy", `{"policyName":"p"}`, "", "cloudwatch_log_resource_policy policy_name=p"},
		{"DeleteResourcePolicy", `{"resourceArn":"arn:aws:logs:us-west-2:111122223333:log-group:g"}`, "", "cloudwatch_log_resource_policy resource_arn=arn:aws:logs:us-west-2:111122223333:log-group:g"},
		{"PutDestinationPolicy", `{"destinationName":"d"}`, "", "cloudwatch_log_destination_policy destination_name=d"},
		{"DeleteDestination", `{"destinationName":"d"}`, "", lines("cloudwatch_log_destination name=d", "+cloudwatch_log_destination_policy destination_name=d")},
		{"CreateDelivery", `{"deliverySourceName":"s"}`, `{"delivery":{"id":"d"}}`, "cloudwatch_log_delivery id=d"},
		{"DeleteDelivery", `{"id":"d"}`, "", "cloudwatch_log_delivery id=d"},
		{"PutDeliverySource", `{"name":"s"}`, "", "cloudwatch_log_delivery_source name=s"},
		{"DeleteDeliveryDestination", `{"name":"d"}`, "", lines("cloudwatch_log_delivery_destination name=d", "+cloudwatch_log_delivery_destination_policy delivery_destination_name=d")},
		{"PutDeliveryDestinationPolicy", `{"deliveryDestinationName":"d"}`, "", "cloudwatch_log_delivery_destination_policy delivery_destination_name=d"},
		{"CreateLogAnomalyDetector", `{}`, `{"anomalyDetectorArn":"arn:aws:logs:us-west-2:111122223333:anomaly-detector:d"}`, "cloudwatch_log_anomaly_detector arn=arn:aws:logs:us-west-2:111122223333:anomaly-detector:d"},
		{"UpdateLogAnomalyDetector", `{"anomalyDetectorArn":"arn:aws:logs:us-west-2:111122223333:anomaly-detector:d"}`, "", "cloudwatch_log_anomaly_detector arn=arn:aws:logs:us-west-2:111122223333:anomaly-detector:d"},
		{"PutQueryDefinition", `{"name":"q"}`, `{"queryDefinitionId":"q-1"}`, "cloudwatch_query_definition query_definition_id=q-1"},
		{"DeleteQueryDefinition", `{"queryDefinitionId":"q-1"}`, "", "cloudwatch_query_definition query_definition_id=q-1"},
		{"AssociateSourceToS3TableIntegration", `{"integrationArn":"arn:i"}`, `{"identifier":"s"}`, "cloudwatch_log_s3_table_integration_source id=s integration_arn=arn:i"},
		{"DisassociateSourceFromS3TableIntegration", `{"identifier":"s"}`, "", "+cloudwatch_log_s3_table_integration_source id=s"},
		{"PutStorageTierPolicy", `{}`, "", "cloudwatch_log_storage_tier_policy"},
	})
}
