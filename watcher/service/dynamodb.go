package service

// DynamoDB names a table by its name, and in the tag and policy calls by its
// ARN. A resource policy's identity is the ARN of a table or of its stream,
// and is compared by what follows table/ in it, so that deleting the table,
// which names it alone, deletes its policy too. Writes of items are data
// events, which Event history does not hold.
var dynamodb = Service{
	Source: "dynamodb.amazonaws.com",

	Rules: []Rule{
		{
			Type:     "aws_dynamodb_table",
			Identity: Fields{"name": {{"request.tableName", ""}}},
			Calls: []string{
				"CreateTable", "DeleteTable", "UpdateContinuousBackups", "UpdateTable", "UpdateTableReplicaAutoScaling",
				"UpdateTimeToLive",
			},
			Seen: []string{"CreateTable", "DeleteTable", "UpdateTable", "UpdateTimeToLive"},
		},
		{
			Type:     "aws_dynamodb_table",
			Identity: Fields{"name": {{"request.targetTableName", ""}}},
			Calls:    []string{"RestoreTableFromBackup", "RestoreTableToPointInTime"},
		},
		{
			Type:     "aws_dynamodb_table",
			Identity: Fields{"name": {{"request.tableCreationParameters.tableName", ""}}},
			Calls:    []string{"ImportTable"},
		},
		{
			Type:     "aws_dynamodb_table",
			Identity: Fields{"name": {{"request.resourceArn", DynamoDBTable}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"TagResource", "UntagResource"},
		},
		{
			Type: "aws_dynamodb_global_secondary_index",
			Identity: Fields{
				"index_name": {{"request.globalSecondaryIndexes[].indexName", ""}},
				"table_name": {{"request.tableName", ""}},
			},
			Calls: []string{"CreateTable"},
			Seen:  []string{"CreateTable"},
		},
		{
			Type: "aws_dynamodb_global_secondary_index",
			Identity: Fields{
				"index_name": {{"request.globalSecondaryIndexUpdates[].create.indexName", ""}},
				"table_name": {{"request.tableName", ""}},
			},
			Calls: []string{"UpdateTable"},
			Seen:  []string{"UpdateTable"},
		},
		{
			Type: "aws_dynamodb_global_secondary_index",
			Identity: Fields{
				"index_name": {{"request.globalSecondaryIndexUpdates[].update.indexName", ""}},
				"table_name": {{"request.tableName", ""}},
			},
			Calls: []string{"UpdateTable"},
			Seen:  []string{"UpdateTable"},
		},
		{
			Type: "aws_dynamodb_global_secondary_index",
			Identity: Fields{
				"index_name": {{"request.globalSecondaryIndexUpdates[].delete.indexName", ""}},
				"table_name": {{"request.tableName", ""}},
			},
			Calls: []string{"UpdateTable"},
			Seen:  []string{"UpdateTable"},
		},
		{
			Type:     "aws_dynamodb_global_secondary_index",
			Identity: Fields{"table_name": {{"request.tableName", ""}}},
			GoesWith: []string{"DeleteTable"},
			Seen:     []string{"DeleteTable"},
		},
		{
			Type:     "aws_dynamodb_resource_policy",
			Identity: Fields{"resource_arn": {{"request.resourceArn", DynamoDBResource}}},
			Calls:    []string{"DeleteResourcePolicy", "PutResourcePolicy"},
			Seen:     []string{"DeleteResourcePolicy", "PutResourcePolicy"},
		},
		{
			// A table is created with a policy, and deleted with it.
			Type:     "aws_dynamodb_resource_policy",
			Identity: Fields{"resource_arn": {{"request.tableName", ""}}},
			Calls:    []string{"CreateTable", "DeleteTable"},
			Seen:     []string{"CreateTable", "DeleteTable"},
		},
		{
			Type:     "aws_dynamodb_table_export",
			Identity: Fields{"arn": {{"response.exportDescription.exportArn", ""}}},
			Calls:    []string{"ExportTableToPointInTime"},
		},
	},
	Identities: map[string]Fields{
		"aws_dynamodb_resource_policy": {"resource_arn": {{"resource_arn", DynamoDBResource}}},
	},

	Without: map[string]string{
		"aws_dynamodb_table_item": "writes of items are data events, which Event history does not hold",
	},
	NotMapped: map[string][]string{
		"aws_dynamodb_contributor_insights has no identity": {"UpdateContributorInsights"},
		"aws_dynamodb_global_table has no identity":         {"CreateGlobalTable", "UpdateGlobalTable", "UpdateGlobalTableSettings"},
		"aws_dynamodb_kinesis_streaming_destination has no identity": {
			"DisableKinesisStreamingDestination", "EnableKinesisStreamingDestination", "UpdateKinesisStreamingDestination",
		},
		"no resource type manages a backup, reserved capacity or the account's ABAC": {
			"CreateBackup", "DeleteBackup", "PurchaseReservedCapacityOfferings", "UpdateAbacStatus",
		},
		"AWS Backup names the table in calls of its own": {"RestoreTableFromAwsBackup", "StartAwsBackupJob"},
	},
	Ignored: map[string][]string{
		"it writes items, a data event": {
			"BatchExecuteStatement", "BatchWriteItem", "DeleteItem", "ExecuteStatement", "ExecuteTransaction", "PutItem",
			"TransactWriteItems", "UpdateItem",
		},
		"it loads items from S3, or cancels that": {"CancelBulkOperation", "StartBulkPutItems"},
		"it is a permission that UpdateTable needs, and not a call": {
			"DeleteTableReplica", "DisassociateTableReplica", "UpdateGlobalTableVersion",
		},
		"it reads": {"DescribeTable"},
		"it injects faults and configures nothing": {"InjectError"},
	},
}
