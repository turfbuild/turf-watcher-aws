package service

import "slices"

// RDS keeps the names of its objects in lower case, whatever case a call
// has, and some calls take an ARN in place of a name: RDSName reads both, in
// the event and in the identity. A DB instance that is in a cluster is
// aws_rds_cluster_instance and one that is not aws_db_instance, and the calls
// on instances do not say which: they are matched to both. The tag calls name
// an object by its ARN.
var rds = Service{
	Source: "rds.amazonaws.com",

	Rules: slices.Concat(
		rdsInstance("aws_db_instance"),
		rdsInstance("aws_rds_cluster_instance"),
		[]Rule{
			{
				Type:     "aws_rds_cluster",
				Identity: Fields{"cluster_identifier": {{"request.dBClusterIdentifier", RDSName}}},
				Calls: []string{
					"AddRoleToDBCluster", "BacktrackDBCluster", "CreateDBCluster", "DeleteDBCluster", "FailoverDBCluster",
					"ModifyCurrentDBClusterCapacity", "ModifyDBCluster", "PromoteReadReplicaDBCluster", "RebootDBCluster",
					"RemoveFromGlobalCluster", "RemoveRoleFromDBCluster", "RestoreDBClusterFromS3", "RestoreDBClusterFromSnapshot",
					"RestoreDBClusterToPointInTime", "StartDBCluster", "StopDBCluster",
				},
				Seen: []string{"CreateDBCluster", "DeleteDBCluster", "ModifyDBCluster"},
			},
			{
				// A failover names the instance that becomes the writer, and not
				// the one that stops being it.
				Type:     "aws_rds_cluster_instance",
				Identity: Fields{"identifier": {{"request.targetDBInstanceIdentifier", RDSName}}},
				Calls:    []string{"FailoverDBCluster"},
			},
			{
				// A failover or a switchover of a global cluster promotes the one
				// that it names, by its ARN.
				Type:     "aws_rds_cluster",
				Identity: Fields{"cluster_identifier": {{"request.targetDbClusterIdentifier", RDSName}}},
				Calls:    []string{"FailoverGlobalCluster", "SwitchoverGlobalCluster"},
			},
			{
				Type:     "aws_rds_cluster",
				Identity: Fields{"cluster_identifier": {{"request.resourceArn", RDSClusterOfARN}}},
				Calls:    []string{"DisableHttpEndpoint", "EnableHttpEndpoint"},
			},
			{
				// A global cluster made from a cluster takes the cluster in. The
				// cluster's ARN says its region, which need not be the call's.
				Type:     "aws_rds_cluster",
				Identity: Fields{"cluster_identifier": {{"request.sourceDBClusterIdentifier", RDSClusterOfARN}}},
				Region:   []From{{"request.sourceDBClusterIdentifier", ARNRegion}},
				Calls:    []string{"CreateGlobalCluster"},
			},
			{
				Type:     "aws_rds_cluster",
				Identity: Fields{"cluster_identifier": blueGreenSource(RDSClusterOfARN)},
				Calls:    []string{"SwitchoverBlueGreenDeployment"},
			},
			{
				Type:     "aws_rds_cluster",
				Identity: Fields{"cluster_identifier": {{"request.resourceIdentifier", RDSClusterOfARN}}},
				Calls:    []string{"ApplyPendingMaintenanceAction"},
			},
			{
				Type:     "aws_rds_cluster",
				Identity: Fields{"cluster_identifier": {{"request.resourceName", RDSClusterOfARN}}},
				Calls:    []string{"AddTagsToResource", "RemoveTagsFromResource"},
			},
			{
				Type:     "aws_db_parameter_group",
				Identity: Fields{"name": {{"request.dBParameterGroupName", RDSName}}},
				Calls:    []string{"CreateDBParameterGroup", "DeleteDBParameterGroup", "ModifyDBParameterGroup", "ResetDBParameterGroup"},
				Seen:     []string{"CreateDBParameterGroup", "DeleteDBParameterGroup", "ModifyDBParameterGroup"},
			},
			{
				Type:     "aws_db_parameter_group",
				Identity: Fields{"name": {{"request.targetDBParameterGroupIdentifier", RDSName}}},
				Calls:    []string{"CopyDBParameterGroup"},
			},
			{
				Type:     "aws_db_parameter_group",
				Identity: Fields{"name": {{"request.resourceName", RDSParameterGroupOfARN}}},
				Calls:    []string{"AddTagsToResource", "RemoveTagsFromResource"},
			},
			{
				Type:     "aws_db_subnet_group",
				Identity: Fields{"name": {{"request.dBSubnetGroupName", RDSName}}},
				Calls:    []string{"CreateDBSubnetGroup", "DeleteDBSubnetGroup", "ModifyDBSubnetGroup"},
				Seen:     []string{"CreateDBSubnetGroup", "DeleteDBSubnetGroup", "ModifyDBSubnetGroup"},
			},
			{
				Type:     "aws_db_subnet_group",
				Identity: Fields{"name": {{"request.resourceName", RDSSubnetGroupOfARN}}},
				Calls:    []string{"AddTagsToResource", "RemoveTagsFromResource"},
			},
			{
				// A region has one default certificate, so the call alone names it.
				Type:     "aws_rds_certificate",
				Identity: Fields{},
				Calls:    []string{"ModifyCertificates"},
			},
			{
				Type:     "aws_rds_integration",
				Identity: Fields{"arn": {{"response.integrationArn", ""}}},
				Calls:    []string{"CreateIntegration", "DeleteIntegration", "ModifyIntegration"},
			},
			{
				Type:     "aws_rds_integration",
				Identity: Fields{"arn": {{"request.resourceName", RDSIntegrationARN}}},
				Calls:    []string{"AddTagsToResource", "RemoveTagsFromResource"},
			},
			{
				// A call names a tenant database by its instance and its name, and
				// the response has its resource ID.
				Type:     "aws_rds_tenant_database",
				Identity: Fields{"tenant_database_resource_id": {{"response.tenantDatabase.tenantDatabaseResourceId", ""}}},
				Calls:    []string{"CreateTenantDatabase", "DeleteTenantDatabase", "ModifyTenantDatabase"},
			},
			{
				Type:     "aws_rds_tenant_database",
				Identity: Fields{"tenant_database_resource_id": {{"request.resourceName", RDSTenantDatabaseOfARN}}},
				Calls:    []string{"AddTagsToResource", "RemoveTagsFromResource"},
			},
		},
	),
	Identities: map[string]Fields{
		"aws_db_instance":          {"identifier": {{"identifier", RDSName}}},
		"aws_rds_cluster_instance": {"identifier": {{"identifier", RDSName}}},
		"aws_rds_cluster":          {"cluster_identifier": {{"cluster_identifier", RDSName}}},
		"aws_db_parameter_group":   {"name": {{"name", RDSName}}},
		"aws_db_subnet_group":      {"name": {{"name", RDSName}}},
	},

	Unnamed: map[string][]Form{
		"AddTagsToResource":      rdsTagged,
		"RemoveTagsFromResource": rdsTagged,
		// The engine is given only when there is no source cluster.
		"CreateGlobalCluster": {{
			At:  "request.engine",
			Why: "a global cluster made without a source cluster takes none in, and aws_rds_global_cluster has no identity",
		}},
		"SwitchoverBlueGreenDeployment": {{
			At:  "request.blueGreenDeploymentIdentifier",
			Why: "its request names only the deployment, and the objects that it renames are in its response",
		}},
	},

	NotMapped: map[string][]string{
		"aws_db_cluster_snapshot has no identity": {"CreateDBClusterSnapshot", "DeleteDBClusterSnapshot", "ModifyDBClusterSnapshotAttribute"},
		"aws_db_event_subscription has no identity": {
			"AddSourceIdentifierToSubscription", "CreateEventSubscription", "DeleteEventSubscription", "ModifyEventSubscription",
			"RemoveSourceIdentifierFromSubscription",
		},
		"aws_db_instance_automated_backups_replication has no identity": {
			"StartDBInstanceAutomatedBackupsReplication", "StopDBInstanceAutomatedBackupsReplication",
		},
		"aws_db_instance_role_association has no identity":  {"AddRoleToDBInstance", "RemoveRoleFromDBInstance"},
		"aws_db_option_group has no identity":               {"CopyOptionGroup", "CreateOptionGroup", "DeleteOptionGroup", "ModifyOptionGroup"},
		"aws_db_proxy has no identity":                      {"CreateDBProxy", "DeleteDBProxy", "ModifyDBProxy"},
		"aws_db_proxy_default_target_group has no identity": {"ModifyDBProxyTargetGroup"},
		"aws_db_proxy_endpoint has no identity":             {"CreateDBProxyEndpoint", "DeleteDBProxyEndpoint", "ModifyDBProxyEndpoint"},
		"aws_db_proxy_target has no identity":               {"DeregisterDBProxyTargets", "RegisterDBProxyTargets"},
		"aws_db_snapshot has no identity":                   {"CreateDBSnapshot", "DeleteDBSnapshot", "ModifyDBSnapshot", "ModifyDBSnapshotAttribute"},
		"aws_db_snapshot_copy has no identity":              {"CopyDBSnapshot"},
		"aws_rds_cluster_activity_stream has no identity":   {"ModifyActivityStream", "StartActivityStream", "StopActivityStream"},
		"aws_rds_cluster_endpoint has no identity":          {"CreateDBClusterEndpoint", "DeleteDBClusterEndpoint", "ModifyDBClusterEndpoint"},
		"aws_rds_cluster_parameter_group has no identity": {
			"CopyDBClusterParameterGroup", "CreateDBClusterParameterGroup", "DeleteDBClusterParameterGroup",
			"ModifyDBClusterParameterGroup", "ResetDBClusterParameterGroup",
		},
		"aws_rds_cluster_snapshot_copy has no identity": {"CopyDBClusterSnapshot"},
		"aws_rds_custom_db_engine_version has no identity": {
			"CreateCustomDBEngineVersion", "DeleteCustomDBEngineVersion", "ModifyCustomDBEngineVersion",
		},
		"aws_rds_export_task has no identity":       {"CancelExportTask", "StartExportTask"},
		"aws_rds_global_cluster has no identity":    {"DeleteGlobalCluster", "ModifyGlobalCluster"},
		"aws_rds_reserved_instance has no identity": {"PurchaseReservedDBInstancesOffering"},
		"aws_rds_shard_group has no identity":       {"CreateDBShardGroup", "DeleteDBShardGroup", "ModifyDBShardGroup", "RebootDBShardGroup"},
		"a blue/green deployment has no resource type, and the green objects that it makes or deletes are in no configuration": {
			"CreateBlueGreenDeployment", "DeleteBlueGreenDeployment",
		},
		"no resource type manages it: a cluster group, a data group, a branch, a capacity reservation, a DB security group, a retained backup": {
			"AddDBClusterToDBClusterGroup", "AuthorizeDBSecurityGroupIngress", "CancelDBCapacityReservation", "CreateBranch",
			"CreateDBCapacityReservation", "CreateDBClusterGroup", "CreateDBClusterGroupSnapshot", "CreateDBSecurityGroup",
			"CreateDataGroup", "DeleteBranch", "DeleteDBClusterAutomatedBackup", "DeleteDBClusterGroup",
			"DeleteDBClusterGroupAutomatedBackup", "DeleteDBClusterGroupSnapshot", "DeleteDBInstanceAutomatedBackup",
			"DeleteDBSecurityGroup", "DeleteDataGroup", "ModifyDBCapacityReservation", "ModifyDBClusterGroup", "ModifyDataGroup",
			"MoveDataGroup", "RemoveDBClusterFromDBClusterGroup", "RemoveTagsFromDataGroup", "RestoreDBClusterGroupFromSnapshot",
			"RestoreDBClusterGroupToPointInTime", "RevokeDBSecurityGroupIngress",
		},
	},
	Ignored: map[string][]string{
		"it acts on a recommendation or resyncs an integration's data, and configures nothing": {
			"ModifyDBRecommendation", "ModifyRecommendation", "ResyncIntegration",
		},
		"it is a permission and not a call": {"CrossRegionCommunication"},
	},
}

// rdsInstance are the rules of a type of DB instance.
func rdsInstance(typ string) []Rule {
	return []Rule{
		{
			Type:     typ,
			Identity: Fields{"identifier": {{"request.dBInstanceIdentifier", RDSName}}},
			Calls: []string{
				"CreateDBInstance", "CreateDBInstanceReadReplica", "DeleteDBInstance", "ModifyDBInstance", "PromoteReadReplica",
				"RebootDBInstance", "RestoreDBInstanceFromDBSnapshot", "RestoreDBInstanceFromS3", "StartDBInstance",
				"StopDBInstance", "SwitchoverReadReplica",
			},
			Seen: []string{"CreateDBInstance", "DeleteDBInstance", "ModifyDBInstance"},
		},
		{
			Type:     typ,
			Identity: Fields{"identifier": {{"request.targetDBInstanceIdentifier", RDSName}}},
			Calls:    []string{"RestoreDBInstanceToPointInTime"},
		},
		{
			Type:     typ,
			Identity: Fields{"identifier": {{"request.resourceIdentifier", RDSInstanceOfARN}}},
			Calls:    []string{"ApplyPendingMaintenanceAction"},
		},
		{
			Type:     typ,
			Identity: Fields{"identifier": {{"request.resourceName", RDSInstanceOfARN}}},
			Calls:    []string{"AddTagsToResource", "RemoveTagsFromResource"},
			Seen:     []string{"AddTagsToResource", "RemoveTagsFromResource"},
		},
		{
			Type:     typ,
			Identity: Fields{"identifier": blueGreenSource(RDSInstanceOfARN)},
			Calls:    []string{"SwitchoverBlueGreenDeployment"},
		},
	}
}

// blueGreenSource is where a blue/green switchover names the blue objects,
// whose names the green ones take: the members of its response's details, or
// its source. format reads one kind of them.
func blueGreenSource(format Format) []From {
	return []From{
		{"response.blueGreenDeployment.switchoverDetails[].sourceMember", format},
		{"response.blueGreenDeployment.source", format},
	}
}

// rdsTagged are the kinds of ARN that the tag calls take and whose objects have
// no identity.
var rdsTagged = kinds("request.resourceName", "it tags an object that has no identity",
	"snapshot:*", "cluster-snapshot:*", "og:*", "cluster-pg:*", "es:*", "db-proxy:*", "db-proxy-endpoint:*",
	"target-group:*", "cluster-endpoint:*", "deployment:*", "global-cluster:*", "ri:*", "secgrp:*", "shard-group:*")
