package service

import "testing"

// The calls of a capture that created, changed and destroyed one object of
// each kind, with the Terraform provider and by hand.
func TestGlueEvents(t *testing.T) {
	// The lineage events are Glue's own.
	testEvents(t, glue, map[string]string{
		"CreateDatabase":    "not_mapped",
		"CreateJob":         "glue_job name=example-job",
		"CreateLineageNode": "not_mapped",
		"CreateRegistry":    "glue_registry arn=example-registry",
		"CreateSchema":      "glue_schema registry_name=example-registry schema_name=example-schema",
		"CreateTable":       "glue_catalog_table catalog_id=111122223333 database_name=example_db name=example_table",
		"DeleteDatabase":    "+glue_catalog_table catalog_id=111122223333 database_name=example_db",
		"DeleteJob":         "glue_job name=example-job",
		"DeleteRegistry": lines(
			"+glue_schema registry_name=example-registry",
			"glue_registry arn=example-registry",
		),
		"DeleteSchema":      "glue_schema registry_name=example-registry schema_name=example-schema",
		"DeleteTable":       "glue_catalog_table catalog_id=111122223333 database_name=example_db name=example_table",
		"TagResource":       "glue_schema registry_name=example-registry schema_name=example-schema",
		"UntagResource":     "glue_job name=example-job",
		"UpdateJob":         "glue_job name=example-job",
		"UpdateLineageNode": "not_mapped",
		"UpdateRegistry":    "glue_registry arn=example-registry",
		"UpdateSchema":      "glue_schema registry_name=example-registry schema_name=example-schema",
		"UpdateTable":       "glue_catalog_table catalog_id=111122223333 database_name=example_db name=example_table",
	})
}

func TestGlueModel(t *testing.T) {
	const (
		arn    = "arn:aws:glue:us-west-2:111122223333:"
		schema = arn + "schema/events/orders"
		table  = "glue_catalog_table catalog_id=111122223333 database_name=sales name=orders"
	)
	testModelled(t, glue, []modelled{
		{"CreateCatalog", `{"name":"lake","catalogInput":{}}`, "", "glue_catalog name=lake"},
		{"UpdateCatalog", `{"catalogId":"lake","catalogInput":{}}`, "", "glue_catalog name=lake"},
		{"DeleteCatalog", `{"catalogId":"lake"}`, "", "glue_catalog name=lake"},
		{"TagResource", `{"resourceArn":"` + arn + `catalog/lake","tagsToAdd":{"a":"b"}}`, "", "glue_catalog name=lake"},
		// A table is named by its catalog, its database and its name, which
		// Glue keeps in lower case.
		{"CreateTable", `{"catalogId":"111122223333","databaseName":"Sales","tableInput":{"name":"Orders"}}`, "", table},
		{"UpdateTable", `{"catalogId":"111122223333","databaseName":"sales","tableInput":{"name":"orders"}}`, "", table},
		{"DeleteTable", `{"catalogId":"111122223333","databaseName":"sales","name":"orders"}`, "", table},
		{"BatchDeleteTable", `{"catalogId":"111122223333","databaseName":"sales","tablesToDelete":["orders","returns"]}`, "", lines(
			table, "glue_catalog_table catalog_id=111122223333 database_name=sales name=returns",
		)},
		// A call that leaves the catalog out means the account's.
		{"DeleteTable", `{"databaseName":"sales","name":"orders"}`, "", table},
		{"CreateTable", `{"databaseName":"sales","tableInput":{"name":"orders"}}`, "", table},
		{"UpdateTable", `{"catalogId":"444455556666","databaseName":"sales","tableInput":{"name":"orders"}}`, "",
			"glue_catalog_table catalog_id=444455556666 database_name=sales name=orders"},
		// Deleting a database deletes its tables, in the catalog that it names
		// or the account's.
		{"DeleteDatabase", `{"catalogId":"111122223333","name":"sales"}`, "", "+glue_catalog_table catalog_id=111122223333 database_name=sales"},
		{"DeleteDatabase", `{"name":"sales"}`, "", "+glue_catalog_table catalog_id=111122223333 database_name=sales"},
		{"CreateDatabase", `{"catalogId":"111122223333","databaseInput":{"name":"sales"}}`, "", "not_mapped"},
		{"CreateJob", `{"name":"etl","role":"r","command":{}}`, `{"name":"etl"}`, "glue_job name=etl"},
		{"UpdateJob", `{"jobName":"etl","jobUpdate":{}}`, "", "glue_job name=etl"},
		{"DeleteJob", `{"jobName":"etl"}`, "", "glue_job name=etl"},
		{"UntagResource", `{"resourceArn":"` + arn + `job/etl","tagsToRemove":["a"]}`, "", "glue_job name=etl"},
		{"TagResource", `{"resourceArn":"` + arn + `crawler/c-1"}`, "", "unnamed"},
		// A registry is named by its name or its ARN.
		{"CreateRegistry", `{"registryName":"events"}`, `{"registryArn":"` + arn + `registry/events"}`, "glue_registry arn=events"},
		{"UpdateRegistry", `{"registryId":{"registryArn":"` + arn + `registry/events"},"description":"d"}`, "", "glue_registry arn=events"},
		{"TagResource", `{"resourceArn":"` + arn + `registry/events"}`, "", "glue_registry arn=events"},
		// Deleting a registry deletes its schemas.
		{"DeleteRegistry", `{"registryId":{"registryName":"events"}}`, "", lines("glue_registry arn=events", "+glue_schema registry_name=events")},
		// A schema is named by its registry and name, or by its ARN.
		{"CreateSchema", `{"registryId":{"registryName":"events"},"schemaName":"orders","dataFormat":"AVRO"}`, `{"schemaArn":"` + schema + `"}`,
			"glue_schema registry_name=events schema_name=orders"},
		{"UpdateSchema", `{"schemaId":{"schemaName":"orders","registryName":"events"},"compatibility":"BACKWARD"}`, "",
			"glue_schema registry_name=events schema_name=orders"},
		{"RegisterSchemaVersion", `{"schemaId":{"schemaArn":"` + schema + `"},"schemaDefinition":"{}"}`, "", "glue_schema registry_name=events schema_name=orders"},
		{"DeleteSchema", `{"schemaId":{"schemaArn":"` + schema + `"}}`, "", "glue_schema registry_name=events schema_name=orders"},
		{"UntagResource", `{"resourceArn":"` + schema + `"}`, "", "glue_schema registry_name=events schema_name=orders"},
		// The Data Catalog's policy, and not a resource's.
		{"PutResourcePolicy", `{"policyInJson":"{}"}`, "", "glue_resource_policy"},
		{"DeleteResourcePolicy", `{}`, "", "glue_resource_policy"},
		{"DeleteResourcePolicy", `{"resourceArn":"` + arn + `catalog/lake"}`, "", ""},
		{"StartJobRun", `{"jobName":"etl"}`, "", "ignored"},
	})
}

// An identity's names are compared in lower case, and a registry's and a
// schema's by what their ARNs have.
func TestGlueIdentity(t *testing.T) {
	got := Default.Identity("aws_glue_catalog_table", map[string]any{"catalog_id": "111122223333", "database_name": "Sales", "name": "Orders"})
	if got["database_name"] != "sales" || got["name"] != "orders" || got["catalog_id"] != "111122223333" {
		t.Errorf("%v", got)
	}
	got = Default.Identity("aws_glue_schema", map[string]any{"arn": "arn:aws:glue:us-west-2:111122223333:schema/events/orders"})
	if got["registry_name"] != "events" || got["schema_name"] != "orders" {
		t.Errorf("%v", got)
	}
}
