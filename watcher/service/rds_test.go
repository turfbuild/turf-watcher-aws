package service

import "testing"

// The calls of a capture that created, changed and destroyed one object of
// each kind, with the Terraform provider and by hand.
func TestRDSEvents(t *testing.T) {
	testEvents(t, rds, map[string]string{
		"AddTagsToResource": lines(
			"db_instance identifier=example-db",
			"rds_cluster_instance identifier=example-db",
		),
		"CreateDBCluster": "rds_cluster cluster_identifier=example-aurora",
		"CreateDBInstance": lines(
			"db_instance identifier=example-db",
			"rds_cluster_instance identifier=example-db",
		),
		"CreateDBParameterGroup": "db_parameter_group name=example-params",
		"CreateDBSubnetGroup":    "db_subnet_group name=example-subnets",
		"DeleteDBCluster":        "rds_cluster cluster_identifier=example-aurora",
		"DeleteDBInstance": lines(
			"db_instance identifier=example-db",
			"rds_cluster_instance identifier=example-db",
		),
		"DeleteDBParameterGroup": "db_parameter_group name=example-params",
		"DeleteDBSubnetGroup":    "db_subnet_group name=example-subnets",
		"ModifyDBCluster":        "rds_cluster cluster_identifier=example-aurora",
		"ModifyDBInstance": lines(
			"db_instance identifier=example-db",
			"rds_cluster_instance identifier=example-db",
		),
		"ModifyDBInstance failed": lines(
			"db_instance identifier=example-db",
			"rds_cluster_instance identifier=example-db",
		),
		"ModifyDBParameterGroup":        "db_parameter_group name=example-params",
		"ModifyDBParameterGroup failed": "db_parameter_group name=example-params",
		"ModifyDBSubnetGroup":           "db_subnet_group name=example-subnets",
		"RemoveTagsFromResource": lines(
			"db_instance identifier=example-db",
			"rds_cluster_instance identifier=example-db",
		),
	})
}

func TestRDSModel(t *testing.T) {
	const arn = "arn:aws:rds:us-west-2:111122223333:"
	both := func(id string) string {
		return lines("db_instance identifier="+id, "rds_cluster_instance identifier="+id)
	}
	testModelled(t, rds, []modelled{
		// RDS keeps names in lower case.
		{"CreateDBInstance", `{"dBInstanceIdentifier":"Orders-DB","engine":"postgres"}`, "", both("orders-db")},
		{"ModifyDBInstance", `{"dBInstanceIdentifier":"orders-db","applyImmediately":true}`, "", both("orders-db")},
		{"RestoreDBInstanceToPointInTime", `{"sourceDBInstanceIdentifier":"orders-db","targetDBInstanceIdentifier":"orders-copy"}`, "", both("orders-copy")},
		{"ApplyPendingMaintenanceAction", `{"resourceIdentifier":"` + arn + `db:orders-db","applyAction":"system-update"}`, "", both("orders-db")},
		{"ApplyPendingMaintenanceAction", `{"resourceIdentifier":"` + arn + `cluster:aurora","applyAction":"system-update"}`, "", "rds_cluster cluster_identifier=aurora"},
		{"AddTagsToResource", `{"resourceName":"` + arn + `db:orders-db"}`, "", both("orders-db")},
		{"AddTagsToResource", `{"resourceName":"` + arn + `cluster:aurora"}`, "", "rds_cluster cluster_identifier=aurora"},
		{"RemoveTagsFromResource", `{"resourceName":"` + arn + `pg:pg16"}`, "", "db_parameter_group name=pg16"},
		{"RemoveTagsFromResource", `{"resourceName":"` + arn + `subgrp:private"}`, "", "db_subnet_group name=private"},
		{"AddTagsToResource", `{"resourceName":"` + arn + `integration:i-1"}`, "", "rds_integration arn=" + arn + "integration:i-1"},
		{"AddTagsToResource", `{"resourceName":"` + arn + `tenant-database:tdb-1"}`, "", "rds_tenant_database tenant_database_resource_id=tdb-1"},
		{"AddTagsToResource", `{"resourceName":"` + arn + `snapshot:s-1"}`, "", "unnamed"},
		{"ModifyDBCluster", `{"dBClusterIdentifier":"Aurora"}`, "", "rds_cluster cluster_identifier=aurora"},
		{"FailoverDBCluster", `{"dBClusterIdentifier":"aurora","targetDBInstanceIdentifier":"aurora-2"}`, "", lines(
			"rds_cluster cluster_identifier=aurora", "rds_cluster_instance identifier=aurora-2",
		)},
		{"RemoveFromGlobalCluster", `{"globalClusterIdentifier":"g","dbClusterIdentifier":"` + arn + `cluster:aurora"}`, "", "rds_cluster cluster_identifier=aurora"},
		{"EnableHttpEndpoint", `{"resourceArn":"` + arn + `cluster:aurora"}`, "", "rds_cluster cluster_identifier=aurora"},
		{"CopyDBParameterGroup", `{"sourceDBParameterGroupIdentifier":"pg16","targetDBParameterGroupIdentifier":"pg16-copy"}`, "", "db_parameter_group name=pg16-copy"},
		{"ModifyDBSubnetGroup", `{"dBSubnetGroupName":"private"}`, "", "db_subnet_group name=private"},
		{"ModifyCertificates", `{"certificateIdentifier":"rds-ca-rsa2048-g1"}`, "", "rds_certificate"},
		{"ModifyIntegration", `{"integrationIdentifier":"i-1"}`, `{"integrationArn":"` + arn + `integration:i-1"}`, "rds_integration arn=" + arn + "integration:i-1"},
		{"DeleteTenantDatabase", `{"dBInstanceIdentifier":"orders-db","tenantDBName":"t1"}`, `{"tenantDatabase":{"tenantDatabaseResourceId":"tdb-1"}}`,
			"rds_tenant_database tenant_database_resource_id=tdb-1"},
		{"CreateDBSnapshot", `{"dBInstanceIdentifier":"orders-db"}`, "", "not_mapped"},
		// A blue/green switchover gives the names of the blue objects to the
		// green ones. Its response names the blue objects; its request names
		// only the deployment.
		{"SwitchoverBlueGreenDeployment", `{"blueGreenDeploymentIdentifier":"bgd-1"}`, `{"blueGreenDeployment":{"source":"` + arn + `db:orders-db",
			"switchoverDetails":[{"sourceMember":"` + arn + `db:orders-db","targetMember":"` + arn + `db:orders-db-green-1"},
			{"sourceMember":"` + arn + `db:orders-db-replica","targetMember":"` + arn + `db:orders-db-replica-green-1"}]}}`,
			lines("db_instance identifier=orders-db", "db_instance identifier=orders-db-replica",
				"rds_cluster_instance identifier=orders-db", "rds_cluster_instance identifier=orders-db-replica")},
		{"SwitchoverBlueGreenDeployment", `{"blueGreenDeploymentIdentifier":"bgd-1"}`, `{"blueGreenDeployment":{"source":"` + arn + `cluster:aurora",
			"switchoverDetails":[{"sourceMember":"` + arn + `cluster:aurora"},{"sourceMember":"` + arn + `db:aurora-1"}]}}`,
			lines("rds_cluster cluster_identifier=aurora", "db_instance identifier=aurora-1", "rds_cluster_instance identifier=aurora-1")},
		{"SwitchoverBlueGreenDeployment", `{"blueGreenDeploymentIdentifier":"bgd-1"}`, "", "unnamed"},
		// A global cluster made from a cluster takes that cluster in.
		{"CreateGlobalCluster", `{"globalClusterIdentifier":"g","sourceDBClusterIdentifier":"` + arn + `cluster:aurora"}`, "", "rds_cluster cluster_identifier=aurora"},
		{"CreateGlobalCluster", `{"globalClusterIdentifier":"g","engine":"aurora-postgresql"}`, "", "unnamed"},
		{"ModifyGlobalCluster", `{"globalClusterIdentifier":"g"}`, "", "not_mapped"},
	})
}

// Some RDS calls are known not to name what they write in some forms.
func TestRDSKnown(t *testing.T) {
	for _, name := range []string{"SwitchoverBlueGreenDeployment", "CreateGlobalCluster"} {
		e := event(t, `{"eventID":"e","eventTime":"2026-11-20T07:07:17Z","eventSource":"rds.amazonaws.com","eventName":"`+name+`",
			"awsRegion":"us-west-2","recipientAccountId":"111122223333","requestParameters":{"globalClusterIdentifier":"g"},"responseElements":null}`)
		if Default.Known(e) == "" {
			t.Errorf("%s: no reason", name)
		}
	}
}

// An identity's name is compared in lower case.
func TestRDSIdentity(t *testing.T) {
	if got := Default.Identity("aws_db_instance", map[string]any{"identifier": "Orders-DB"}); got["identifier"] != "orders-db" {
		t.Errorf("%v", got)
	}
}
