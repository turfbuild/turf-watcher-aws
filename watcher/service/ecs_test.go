package service

import "testing"

// The calls of a capture that created, changed and destroyed one object of
// each kind, with the Terraform provider and by hand.
func TestECSEvents(t *testing.T) {
	testEvents(t, ecs, map[string]string{
		"CreateCluster":            "ecs_cluster name=example-cluster",
		"CreateService":            "ecs_service cluster=example-cluster name=example-svc",
		"DeleteCluster":            "ecs_cluster name=example-cluster",
		"DeleteService":            "ecs_service cluster=example-cluster name=example-svc",
		"DeleteTaskDefinitions":    "ignored",
		"DeregisterTaskDefinition": "ecs_task_definition family=example-task revision=1",
		"RegisterTaskDefinition":   "ecs_task_definition family=example-task revision=1",
		"TagResource":              "ecs_cluster name=example-cluster",
		"UntagResource":            "ecs_cluster name=example-cluster",
		"UpdateCluster":            "ecs_cluster name=example-cluster",
		"UpdateClusterSettings":    "ecs_cluster name=example-cluster",
		"UpdateService":            "ecs_service cluster=example-cluster name=example-svc",
	})
}

func TestECSModel(t *testing.T) {
	const arn = "arn:aws:ecs:us-west-2:111122223333:"
	testModelled(t, ecs, []modelled{
		{"CreateCluster", `{"clusterName":"prod"}`, "", "ecs_cluster name=prod"},
		// A call without a cluster is for the one named default.
		{"CreateCluster", `{}`, "", "ecs_cluster name=default"},
		{"UpdateClusterSettings", `{"cluster":"` + arn + `cluster/prod"}`, "", "ecs_cluster name=prod"},
		{"TagResource", `{"resourceArn":"` + arn + `cluster/prod"}`, "", "ecs_cluster name=prod"},
		{"CreateService", `{"cluster":"prod","serviceName":"web"}`, "", "ecs_service cluster=prod name=web"},
		{"CreateService", `{"serviceName":"web"}`, "", "ecs_service cluster=default name=web"},
		{"UpdateService", `{"cluster":"` + arn + `cluster/prod","service":"web","desiredCount":3}`, "", "ecs_service cluster=prod name=web"},
		// A service by its name alone is in the default cluster.
		{"UpdateService", `{"service":"web"}`, "", "ecs_service cluster=default name=web"},
		{"DeleteService", `{"service":"web"}`, "", "ecs_service cluster=default name=web"},
		// The newer ARN of a service has its cluster. The older does not, and a
		// call that names no cluster is for the default one.
		{"DeleteService", `{"service":"` + arn + `service/prod/web"}`, "", "ecs_service cluster=prod name=web"},
		{"DeleteService", `{"service":"` + arn + `service/web"}`, "", "ecs_service cluster=default name=web"},
		{"DeleteService", `{"cluster":"prod","service":"` + arn + `service/web"}`, "", "ecs_service cluster=prod name=web"},
		// A default stands only for a cluster left out, and not for one of
		// another kind, or an ARN of something else.
		{"DeleteCluster", `{"cluster":"` + arn + `service/prod/web"}`, "", "unnamed"},
		{"UpdateCluster", `{"cluster":"arn:aws:eks:us-west-2:111122223333:cluster/prod"}`, "", "unnamed"},
		{"DeleteService", `{"cluster":"` + arn + `capacity-provider/spot","service":"web"}`, "", "unnamed"},
		{"CreateService", `{"cluster":"` + arn + `task/prod/t1","serviceName":"web"}`, "", "unnamed"},
		{"UpdateService", `{"cluster":"","service":"web"}`, "", "ecs_service cluster=default name=web"},
		{"TagResource", `{"resourceArn":"` + arn + `service/prod/web"}`, "", "ecs_service cluster=prod name=web"},
		// A tag by the older ARN has no cluster to default.
		{"TagResource", `{"resourceArn":"` + arn + `service/web"}`, "", "unnamed"},
		{"StopServiceDeployment", `{"serviceDeploymentArn":"` + arn + `service-deployment/prod/web/d-1"}`, "", "ecs_service cluster=prod name=web"},
		{"RegisterTaskDefinition", `{"family":"web"}`, `{"taskDefinition":{"family":"web","revision":7}}`, "ecs_task_definition family=web revision=7"},
		{"DeregisterTaskDefinition", `{"taskDefinition":"web:7"}`, "", "ecs_task_definition family=web revision=7"},
		{"DeregisterTaskDefinition", `{"taskDefinition":"` + arn + `task-definition/web:7"}`, "", "ecs_task_definition family=web revision=7"},
		{"UntagResource", `{"resourceArn":"` + arn + `task-definition/web:7"}`, "", "ecs_task_definition family=web revision=7"},
		{"CreateCapacityProvider", `{"name":"spot"}`, "", "ecs_capacity_provider arn=spot"},
		{"DeleteCapacityProvider", `{"capacityProvider":"` + arn + `capacity-provider/spot"}`, "", "ecs_capacity_provider arn=spot"},
		{"CreateDaemon", `{"daemonName":"logs"}`, `{"daemonArn":"` + arn + `daemon/prod/logs"}`, "ecs_daemon arn=" + arn + "daemon/prod/logs"},
		{"TagResource", `{"resourceArn":"` + arn + `daemon/prod/logs"}`, "", "ecs_daemon arn=" + arn + "daemon/prod/logs"},
		{"DeleteDaemonTaskDefinition", `{"daemonTaskDefinition":"agent:2"}`, "", "ecs_daemon_task_definition arn=agent:2"},
		{"RegisterDaemonTaskDefinition", `{"family":"agent"}`, `{"daemonTaskDefinitionArn":"` + arn + `daemon-task-definition/agent:2"}`, "ecs_daemon_task_definition arn=agent:2"},
		{"RunTask", `{"cluster":"prod"}`, "", "ignored"},
		{"DeleteTaskDefinitions", `{"taskDefinitions":["web:6","api:2"]}`, "", "ignored"},
	})
}

// An identity of a service may have its cluster's name or its ARN.
func TestECSIdentity(t *testing.T) {
	for cluster, want := range map[string]string{"prod": "prod", "arn:aws:ecs:us-west-2:111122223333:cluster/prod": "prod"} {
		got := Default.Identity("aws_ecs_service", map[string]any{"cluster": cluster, "name": "web"})
		if got["cluster"] != want || got["name"] != "web" {
			t.Errorf("%s: %v", cluster, got)
		}
	}
	if got := Default.Identity("aws_ecs_capacity_provider", map[string]any{"arn": "arn:aws:ecs:us-west-2:111122223333:capacity-provider/spot"}); got["arn"] != "spot" {
		t.Errorf("capacity provider: %v", got)
	}
}
