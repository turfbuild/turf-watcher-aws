package service

import "testing"

// The calls of a capture that created, changed and destroyed one object of
// each kind, with the Terraform provider and by hand.
func TestDynamoDBEvents(t *testing.T) {
	testEvents(t, dynamodb, map[string]string{
		"CreateTable": lines(
			"dynamodb_global_secondary_index index_name=example-gsi table_name=example-table",
			"dynamodb_resource_policy resource_arn=example-table",
			"dynamodb_table name=example-table",
		),
		"DeleteResourcePolicy": "dynamodb_resource_policy resource_arn=example-table",
		"DeleteTable": lines(
			"+dynamodb_global_secondary_index table_name=example-table",
			"dynamodb_resource_policy resource_arn=example-table",
			"dynamodb_table name=example-table",
		),
		"DeleteTable failed": lines(
			"+dynamodb_global_secondary_index table_name=example-table",
			"dynamodb_resource_policy resource_arn=example-table",
			"dynamodb_table name=example-table",
		),
		"PutResourcePolicy":  "dynamodb_resource_policy resource_arn=example-table",
		"TagResource":        "dynamodb_table name=example-table",
		"UntagResource":      "dynamodb_table name=example-table",
		"UpdateTable":        "dynamodb_table name=example-table",
		"UpdateTable failed": "dynamodb_table name=example-table",
		"UpdateTimeToLive":   "dynamodb_table name=example-table",
	})
}

func TestDynamoDBModel(t *testing.T) {
	const table = "arn:aws:dynamodb:us-west-2:111122223333:table/orders"
	testModelled(t, dynamodb, []modelled{
		{"CreateTable", `{"tableName":"orders","globalSecondaryIndexes":[{"indexName":"by-day"},{"indexName":"by-user"}]}`, "", lines(
			"dynamodb_global_secondary_index index_name=by-day table_name=orders", "dynamodb_global_secondary_index index_name=by-user table_name=orders",
			"dynamodb_resource_policy resource_arn=orders", "dynamodb_table name=orders",
		)},
		{"UpdateTable", `{"tableName":"orders","globalSecondaryIndexUpdates":[{"delete":{"indexName":"by-day"}},{"update":{"indexName":"by-user"}}]}`, "", lines(
			"dynamodb_global_secondary_index index_name=by-day table_name=orders", "dynamodb_global_secondary_index index_name=by-user table_name=orders",
			"dynamodb_table name=orders",
		)},
		{"UpdateTable", `{"tableName":"orders","billingMode":"PAY_PER_REQUEST"}`, "", "dynamodb_table name=orders"},
		{"DeleteTable", `{"tableName":"orders"}`, "", lines(
			"+dynamodb_global_secondary_index table_name=orders", "dynamodb_resource_policy resource_arn=orders", "dynamodb_table name=orders",
		)},
		{"UpdateTimeToLive", `{"tableName":"orders"}`, "", "dynamodb_table name=orders"},
		{"RestoreTableToPointInTime", `{"sourceTableName":"orders","targetTableName":"orders-copy"}`, "", "dynamodb_table name=orders-copy"},
		{"ImportTable", `{"tableCreationParameters":{"tableName":"imported"}}`, "", "dynamodb_table name=imported"},
		{"TagResource", `{"resourceArn":"` + table + `"}`, "", "dynamodb_table name=orders"},
		{"TagResource", `{"resourceArn":"` + table + `/index/by-day"}`, "", "unnamed"},
		{"PutResourcePolicy", `{"resourceArn":"` + table + `"}`, "", "dynamodb_resource_policy resource_arn=orders"},
		{"DeleteResourcePolicy", `{"resourceArn":"` + table + `/stream/2026-11-20T07:07:17.000"}`, "", "dynamodb_resource_policy resource_arn=orders/stream/2026-11-20T07:07:17.000"},
		{"ExportTableToPointInTime", `{"tableArn":"` + table + `"}`, `{"exportDescription":{"exportArn":"` + table + `/export/e-1"}}`, "dynamodb_table_export arn=" + table + "/export/e-1"},
		{"PutItem", `{"tableName":"orders"}`, "", "ignored"},
	})
}
