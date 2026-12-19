package service

// ECS takes a cluster, a service or a capacity provider by its name or its
// ARN, and a task definition as family:revision or its ARN. A call that
// leaves out the cluster means the one named default. A service's ARN has its
// cluster in the newer form, service/cluster/name, and not in the older,
// service/name: a call by that form names the cluster that it gives, or the
// default one, and a tag by it is not matched.
var ecs = Service{
	Source: "ecs.amazonaws.com",

	Rules: []Rule{
		{
			Type:     "aws_ecs_cluster",
			Identity: Fields{"name": {{"request.clusterName", ""}}},
			Defaults: map[string]string{"name": "default"},
			Calls:    []string{"CreateCluster"},
			Seen:     []string{"CreateCluster"},
		},
		{
			Type:     "aws_ecs_cluster",
			Identity: Fields{"name": {{"request.cluster", ECSCluster}}},
			Defaults: map[string]string{"name": "default"},
			Calls:    []string{"DeleteCluster", "PutClusterCapacityProviders", "UpdateCluster", "UpdateClusterSettings"},
			Seen:     []string{"DeleteCluster", "UpdateCluster", "UpdateClusterSettings"},
		},
		{
			Type:     "aws_ecs_cluster",
			Identity: Fields{"name": {{"request.resourceArn", ECSCluster}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"TagResource", "UntagResource"},
		},
		{
			Type: "aws_ecs_service",
			Identity: Fields{
				"cluster": {{"request.cluster", ECSCluster}},
				"name":    {{"request.serviceName", ""}},
			},
			Defaults: map[string]string{"cluster": "default"},
			Calls:    []string{"CreateService"},
			Seen:     []string{"CreateService"},
		},
		{
			Type: "aws_ecs_service",
			Identity: Fields{
				"cluster": {{"request.cluster", ECSCluster}, {"request.service", ECSServiceClusterOfARN}},
				"name":    {{"request.service", ECSService}},
			},
			Defaults: map[string]string{"cluster": "default"},
			Calls:    []string{"DeleteService", "UpdateService", "UpdateServicePrimaryTaskSet"},
			Seen:     []string{"DeleteService", "UpdateService"},
		},
		{
			Type: "aws_ecs_service",
			Identity: Fields{
				"cluster": {{"request.resourceArn", ECSServiceClusterOfARN}},
				"name":    {{"request.resourceArn", ECSService}},
			},
			Calls: []string{"TagResource", "UntagResource"},
			Seen:  []string{"TagResource", "UntagResource"},
		},
		{
			// Stopping a deployment rolls the service back.
			Type: "aws_ecs_service",
			Identity: Fields{
				"cluster": {{"request.serviceDeploymentArn", ECSDeploymentClusterOfARN}},
				"name":    {{"request.serviceDeploymentArn", ECSDeploymentServiceOfARN}},
			},
			Calls: []string{"ContinueServiceDeployment", "StopServiceDeployment"},
		},
		{
			Type: "aws_ecs_task_definition",
			Identity: Fields{
				"family":   {{"request.family", ""}},
				"revision": {{"response.taskDefinition.revision", ""}},
			},
			Calls: []string{"RegisterTaskDefinition"},
			Seen:  []string{"RegisterTaskDefinition"},
		},
		{
			Type: "aws_ecs_task_definition",
			Identity: Fields{
				"family":   {{"request.taskDefinition", TaskDefinitionFamily}},
				"revision": {{"request.taskDefinition", TaskDefinitionRevision}},
			},
			Calls: []string{"DeregisterTaskDefinition"},
			Seen:  []string{"DeregisterTaskDefinition"},
		},
		{
			Type: "aws_ecs_task_definition",
			Identity: Fields{
				"family":   {{"request.resourceArn", TaskDefinitionFamily}},
				"revision": {{"request.resourceArn", TaskDefinitionRevision}},
			},
			Calls: []string{"TagResource", "UntagResource"},
			Seen:  []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_ecs_capacity_provider",
			Identity: Fields{"arn": {{"request.name", ECSCapacityProvider}}},
			Calls:    []string{"CreateCapacityProvider", "UpdateCapacityProvider"},
		},
		{
			Type:     "aws_ecs_capacity_provider",
			Identity: Fields{"arn": {{"request.capacityProvider", ECSCapacityProvider}}},
			Calls:    []string{"DeleteCapacityProvider"},
		},
		{
			Type:     "aws_ecs_capacity_provider",
			Identity: Fields{"arn": {{"request.resourceArn", ECSCapacityProvider}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_ecs_daemon",
			Identity: Fields{"arn": {{"response.daemonArn", ""}}},
			Calls:    []string{"CreateDaemon"},
		},
		{
			Type:     "aws_ecs_daemon",
			Identity: Fields{"arn": {{"request.daemonArn", ""}}},
			Calls:    []string{"DeleteDaemon", "UpdateDaemon"},
		},
		{
			Type:     "aws_ecs_daemon",
			Identity: Fields{"arn": {{"request.resourceArn", DaemonARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_ecs_daemon_task_definition",
			Identity: Fields{"arn": {{"response.daemonTaskDefinitionArn", DaemonTaskDefinition}}},
			Calls:    []string{"RegisterDaemonTaskDefinition"},
		},
		{
			Type:     "aws_ecs_daemon_task_definition",
			Identity: Fields{"arn": {{"request.daemonTaskDefinition", DaemonTaskDefinition}}},
			Calls:    []string{"DeleteDaemonTaskDefinition"},
		},
		{
			Type:     "aws_ecs_daemon_task_definition",
			Identity: Fields{"arn": {{"request.resourceArn", DaemonTaskDefinition}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"TagResource", "UntagResource"},
		},
	},
	Identities: map[string]Fields{
		"aws_ecs_service": {
			"cluster": {{"cluster", ECSCluster}},
			"name":    {{"name", ""}},
		},
		"aws_ecs_capacity_provider":      {"arn": {{"arn", ECSCapacityProvider}}},
		"aws_ecs_daemon_task_definition": {"arn": {{"arn", DaemonTaskDefinition}}},
	},

	Unnamed: map[string]string{
		"TagResource":   "a service by the older form of its ARN does not name its cluster, and tasks, task sets and container instances have no identity",
		"UntagResource": "a service by the older form of its ARN does not name its cluster, and tasks, task sets and container instances have no identity",
	},

	NotMapped: map[string][]string{
		"aws_ecs_account_setting_default has no identity, and no resource type manages a principal's settings": {
			"DeleteAccountSetting", "PutAccountSetting", "PutAccountSettingDefault",
		},
		"aws_ecs_express_gateway_service has no identity": {
			"CreateExpressGatewayService", "DeleteExpressGatewayService", "UpdateExpressGatewayService",
		},
		"aws_ecs_task_set has no identity": {"CreateTaskSet", "DeleteTaskSet", "UpdateTaskSet"},
		"no resource type manages a gateway": {
			"AssociateGatewayWithCluster", "CreateGateway", "DeleteGateway", "DisassociateGatewayFromCluster", "UpdateGateway",
		},
	},
	Ignored: map[string][]string{
		"it runs, stops or protects tasks, which no configuration holds": {
			"ExecuteCommand", "RunTask", "StartTask", "StopTask", "UpdateTaskProtection",
		},
		"the container agent calls it about its instance and tasks": {
			"DeregisterContainerInstance", "DiscoverPollEndpoint", "Poll", "PutSystemLogEvents", "RegisterContainerInstance",
			"StartTelemetrySession", "SubmitAttachmentStateChanges", "SubmitContainerStateChange", "SubmitTaskStateChange",
			"UpdateContainerAgent", "UpdateContainerInstancesState",
		},
		"it sets attributes of container instances, which no resource type manages":                  {"DeleteAttributes", "PutAttributes"},
		"it deletes task definitions that are deregistered already, and so gone for their resources": {"DeleteTaskDefinitions"},
		"it is a permission and not a call":                                                          {"AllowVendedLogDeliveryForResource"},
	},
}
