package service

// CloudWatch Logs takes a log group by name in logGroupName, and by name or ARN
// in logGroupIdentifier.
var logs = Service{
	Source: "logs.amazonaws.com",

	Rules: []Rule{
		{
			Type:     "aws_cloudwatch_log_group",
			Identity: Fields{"name": {{"request.logGroupName", ""}}},
			Calls: []string{
				"CreateLogGroup", "DeleteLogGroup", "DeleteRetentionPolicy", "PutRetentionPolicy", "TagLogGroup", "UntagLogGroup",
			},
			Seen: []string{"CreateLogGroup", "DeleteLogGroup"},
		},
		{
			Type:     "aws_cloudwatch_log_group",
			Identity: Fields{"name": {{"request.logGroupIdentifier", LogGroup}}},
			Calls:    []string{"PutLogGroupDeletionProtection"},
		},
		{
			// A resource identifier can also be of the account's query results.
			Type:     "aws_cloudwatch_log_group",
			Identity: Fields{"name": {{"request.logGroupName", ""}, {"request.resourceIdentifier", LogGroupOfARN}}},
			Calls:    []string{"AssociateKmsKey", "DisassociateKmsKey"},
		},
		{
			Type:     "aws_cloudwatch_log_group",
			Identity: Fields{"name": {{"request.resourceArn", LogGroupOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type: "aws_cloudwatch_log_stream",
			Identity: Fields{
				"log_group_name": {{"request.logGroupName", ""}},
				"name":           {{"request.logStreamName", ""}},
			},
			Calls:    []string{"CreateLogStream", "DeleteLogStream"},
			GoesWith: []string{"DeleteLogGroup"},
			Seen:     []string{"CreateLogStream", "DeleteLogGroup"},
		},
		{
			Type: "aws_cloudwatch_log_metric_filter",
			Identity: Fields{
				"log_group_name": {{"request.logGroupName", ""}},
				"name":           {{"request.filterName", ""}},
			},
			Calls:    []string{"DeleteMetricFilter", "PutMetricFilter"},
			GoesWith: []string{"DeleteLogGroup"},
			Seen:     []string{"DeleteLogGroup"},
		},
		{
			Type: "aws_cloudwatch_log_subscription_filter",
			Identity: Fields{
				"log_group_name": {{"request.logGroupName", ""}},
				"name":           {{"request.filterName", ""}},
			},
			Calls:    []string{"DeleteSubscriptionFilter", "PutSubscriptionFilter"},
			GoesWith: []string{"DeleteLogGroup"},
			Seen:     []string{"DeleteLogGroup"},
		},
		{
			Type:     "aws_cloudwatch_log_data_protection_policy",
			Identity: Fields{"log_group_name": {{"request.logGroupIdentifier", LogGroup}, {"request.logGroupName", ""}}},
			Calls:    []string{"DeleteDataProtectionPolicy", "PutDataProtectionPolicy"},
			GoesWith: []string{"DeleteLogGroup"},
			Seen:     []string{"DeleteLogGroup"},
		},
		{
			Type:     "aws_cloudwatch_log_index_policy",
			Identity: Fields{"log_group_name": {{"request.logGroupIdentifier", LogGroup}, {"request.logGroupName", ""}}},
			Calls:    []string{"DeleteIndexPolicy", "PutIndexPolicy"},
			GoesWith: []string{"DeleteLogGroup"},
			Seen:     []string{"DeleteLogGroup"},
		},
		{
			Type:     "aws_cloudwatch_log_transformer",
			Identity: Fields{"log_group_name": {{"request.logGroupIdentifier", LogGroup}, {"request.logGroupName", ""}}},
			Calls:    []string{"DeleteTransformer", "PutTransformer"},
			GoesWith: []string{"DeleteLogGroup"},
			Seen:     []string{"DeleteLogGroup"},
		},
		{
			Type: "aws_cloudwatch_log_account_policy",
			Identity: Fields{
				"policy_name": {{"request.policyName", ""}},
				"policy_type": {{"request.policyType", ""}},
			},
			Calls: []string{"DeleteAccountPolicy", "PutAccountPolicy"},
		},
		{
			// A policy is the account's, by name, or one resource's, by ARN.
			Type: "aws_cloudwatch_log_resource_policy",
			Identity: Fields{
				"policy_name":  {{"request.policyName", ""}},
				"resource_arn": {{"request.resourceArn", ""}},
			},
			Optional: []string{"policy_name", "resource_arn"},
			Calls:    []string{"DeleteResourcePolicy", "PutResourcePolicy"},
		},
		{
			Type:     "aws_cloudwatch_log_destination",
			Identity: Fields{"name": {{"request.destinationName", ""}}},
			Calls:    []string{"DeleteDestination", "PutDestination"},
		},
		{
			Type:     "aws_cloudwatch_log_destination",
			Identity: Fields{"name": {{"request.resourceArn", LogDestinationOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_cloudwatch_log_destination_policy",
			Identity: Fields{"destination_name": {{"request.destinationName", ""}}},
			Calls:    []string{"PutDestinationPolicy"},
			GoesWith: []string{"DeleteDestination"},
		},
		{
			Type:     "aws_cloudwatch_log_delivery",
			Identity: Fields{"id": {{"response.delivery.id", ""}}},
			Calls:    []string{"CreateDelivery"},
		},
		{
			Type:     "aws_cloudwatch_log_delivery",
			Identity: Fields{"id": {{"request.id", ""}}},
			Calls:    []string{"DeleteDelivery", "UpdateDeliveryConfiguration"},
		},
		{
			Type:     "aws_cloudwatch_log_delivery",
			Identity: Fields{"id": {{"request.resourceArn", DeliveryOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_cloudwatch_log_delivery_source",
			Identity: Fields{"name": {{"request.name", ""}}},
			Calls:    []string{"DeleteDeliverySource", "PutDeliverySource"},
		},
		{
			Type:     "aws_cloudwatch_log_delivery_source",
			Identity: Fields{"name": {{"request.resourceArn", DeliverySourceOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_cloudwatch_log_delivery_destination",
			Identity: Fields{"name": {{"request.name", ""}}},
			Calls:    []string{"DeleteDeliveryDestination", "PutDeliveryDestination"},
		},
		{
			Type:     "aws_cloudwatch_log_delivery_destination",
			Identity: Fields{"name": {{"request.resourceArn", DeliveryDestinationOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_cloudwatch_log_delivery_destination_policy",
			Identity: Fields{"delivery_destination_name": {{"request.deliveryDestinationName", ""}}},
			Calls:    []string{"DeleteDeliveryDestinationPolicy", "PutDeliveryDestinationPolicy"},
		},
		{
			Type:     "aws_cloudwatch_log_delivery_destination_policy",
			Identity: Fields{"delivery_destination_name": {{"request.name", ""}}},
			GoesWith: []string{"DeleteDeliveryDestination"},
		},
		{
			Type:     "aws_cloudwatch_log_anomaly_detector",
			Identity: Fields{"arn": {{"response.anomalyDetectorArn", ""}}},
			Calls:    []string{"CreateLogAnomalyDetector"},
		},
		{
			Type:     "aws_cloudwatch_log_anomaly_detector",
			Identity: Fields{"arn": {{"request.anomalyDetectorArn", ""}}},
			Calls:    []string{"DeleteLogAnomalyDetector", "UpdateLogAnomalyDetector"},
		},
		{
			Type:     "aws_cloudwatch_log_anomaly_detector",
			Identity: Fields{"arn": {{"request.resourceArn", AnomalyDetectorARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_cloudwatch_query_definition",
			Identity: Fields{"query_definition_id": {{"response.queryDefinitionId", ""}}},
			Calls:    []string{"PutQueryDefinition"},
		},
		{
			Type:     "aws_cloudwatch_query_definition",
			Identity: Fields{"query_definition_id": {{"request.queryDefinitionId", ""}}},
			Calls:    []string{"DeleteQueryDefinition"},
		},
		{
			Type: "aws_cloudwatch_log_s3_table_integration_source",
			Identity: Fields{
				"integration_arn": {{"request.integrationArn", ""}},
				"id":              {{"response.identifier", ""}},
			},
			Calls: []string{"AssociateSourceToS3TableIntegration"},
		},
		{
			// It names the source alone.
			Type:     "aws_cloudwatch_log_s3_table_integration_source",
			Identity: Fields{"id": {{"request.identifier", ""}}},
			GoesWith: []string{"DisassociateSourceFromS3TableIntegration"},
		},
		{
			// One in each account and region.
			Type:     "aws_cloudwatch_log_storage_tier_policy",
			Identity: Fields{},
			Calls:    []string{"PutStorageTierPolicy"},
		},
	},

	Identities: map[string]Fields{
		"aws_cloudwatch_log_data_protection_policy": {"log_group_name": {{"log_group_name", LogGroup}}},
		"aws_cloudwatch_log_index_policy":           {"log_group_name": {{"log_group_name", LogGroup}}},
		"aws_cloudwatch_log_transformer":            {"log_group_name": {{"log_group_arn", LogGroup}}},
	},

	Unnamed: map[string][]Form{
		"AssociateKmsKey":    queryResults,
		"DisassociateKmsKey": queryResults,
	},

	NotMapped: map[string][]string{
		"no resource type manages it": {
			"CreateLogDelivery", "CreateLookupTable", "CreateScheduledQuery",
			"DeleteIntegration", "DeleteLogDelivery", "DeleteLookupTable",
			"DeletePipelineRule", "DeleteScheduledQuery", "DeleteSyslogConfiguration",
			"PutBearerTokenAuthentication", "PutIntegration", "PutPipelineRule",
			"PutSyslogConfiguration", "UpdateAnomaly", "UpdateLogDelivery",
			"UpdateLookupTable", "UpdateScheduledQuery",
		},
	},
	Ignored: map[string][]string{
		"it moves log data and configures nothing": {
			"CancelExportTask", "CancelImportTask", "CreateExportTask",
			"CreateImportTask", "PutLogEvents",
		},
		"it is a permission and not a call": {
			"CallWithBearerToken", "IntegrateWithDataset", "IntegrateWithS3Table",
			"Link", "ProcessWithPipeline",
		},
	},
}

// queryResults is the target of a key for the results of Logs Insights
// queries, arn:aws:logs:us-west-2:111122223333:query-result:*.
var queryResults = kinds("request.resourceIdentifier",
	"a key for the results of Logs Insights queries is the account's, and no resource type manages it", "query-result:*")
