package service

import "testing"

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
		{"AddTagsToResource", `{"resourceName":"` + arn + `snapshot:s-1"}`, "", ""},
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
		{"CreateDBSnapshot", `{"dBInstanceIdentifier":"orders-db"}`, "", "ignored"},
	})
}

// An identity's name is compared in lower case.
func TestRDSIdentity(t *testing.T) {
	if got := Default.Identity("aws_db_instance", map[string]any{"identifier": "Orders-DB"}); got["identifier"] != "orders-db" {
		t.Errorf("%v", got)
	}
}
