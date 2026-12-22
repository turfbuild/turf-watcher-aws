package service

// MSK names a cluster, a replicator and a channel by their ARNs, and a topic by
// its cluster's ARN and its name. A provisioned and a serverless cluster have
// ARNs of one form, cluster/name/uuid, and each is its own type: a call on a
// cluster is matched to both, and only the one that has the ARN matches.
// Deleting a cluster deletes its topics and channels. A channel's identity has
// its cluster's ARN, and the ARN that the tag calls take names the cluster
// only by its name and ID. The tag calls take configurations and VPC
// connections too, which have no identity.
var kafka = Service{
	Source: "kafka.amazonaws.com",

	Rules: []Rule{
		{
			Type: "aws_msk_channel",
			Identity: Fields{
				"arn":         {{"response.channelArn", ""}},
				"cluster_arn": {{"request.clusterArn", ""}},
			},
			Calls: []string{"CreateChannel"},
		},
		{
			Type: "aws_msk_channel",
			Identity: Fields{
				"arn":         {{"request.channelArn", ""}},
				"cluster_arn": {{"request.clusterArn", ""}},
			},
			Calls: []string{"DeleteChannel", "UpdateChannel"},
		},
		{
			Type:     "aws_msk_channel",
			Identity: Fields{"cluster_arn": {{"request.clusterArn", ""}}},
			GoesWith: []string{"DeleteCluster"},
		},
		{
			Type:     "aws_msk_cluster",
			Identity: Fields{"arn": {{"response.clusterArn", ""}}},
			Calls:    []string{"CreateCluster", "CreateClusterV2"},
		},
		{
			Type:     "aws_msk_cluster",
			Identity: Fields{"arn": {{"request.clusterArn", ""}}},
			Calls: []string{
				"DeleteCluster", "UpdateBrokerCount", "UpdateBrokerStorage", "UpdateBrokerType", "UpdateClusterConfiguration",
				"UpdateClusterKafkaVersion", "UpdateConnectivity", "UpdateMonitoring", "UpdateRebalancing", "UpdateSecurity",
				"UpdateStorage",
			},
		},
		{
			Type:     "aws_msk_cluster",
			Identity: Fields{"arn": {{"request.resourceArn", KafkaClusterARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_msk_replicator",
			Identity: Fields{"arn": {{"response.replicatorArn", ""}}},
			Calls:    []string{"CreateReplicator"},
		},
		{
			Type:     "aws_msk_replicator",
			Identity: Fields{"arn": {{"request.replicatorArn", ""}}},
			Calls:    []string{"DeleteReplicator", "UpdateReplicationInfo"},
		},
		{
			Type:     "aws_msk_replicator",
			Identity: Fields{"arn": {{"request.resourceArn", KafkaReplicatorARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_msk_serverless_cluster",
			Identity: Fields{"arn": {{"response.clusterArn", ""}}},
			Calls:    []string{"CreateClusterV2"},
		},
		{
			Type:     "aws_msk_serverless_cluster",
			Identity: Fields{"arn": {{"request.clusterArn", ""}}},
			Calls:    []string{"DeleteCluster"},
		},
		{
			Type:     "aws_msk_serverless_cluster",
			Identity: Fields{"arn": {{"request.resourceArn", KafkaClusterARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type: "aws_msk_topic",
			Identity: Fields{
				"cluster_arn": {{"request.clusterArn", ""}},
				"name":        {{"request.topicName", ""}},
			},
			Calls: []string{"CreateTopic", "DeleteTopic", "UpdateTopic"},
		},
		{
			Type:     "aws_msk_topic",
			Identity: Fields{"cluster_arn": {{"request.clusterArn", ""}}},
			GoesWith: []string{"DeleteCluster"},
		},
	},
	Unnamed: map[string][]Form{
		"TagResource":   kafkaTagged,
		"UntagResource": kafkaTagged,
	},

	NotMapped: map[string][]string{
		"aws_msk_cluster_policy has no identity":           {"DeleteClusterPolicy", "PutClusterPolicy"},
		"aws_msk_configuration has no identity":            {"CreateConfiguration", "DeleteConfiguration", "UpdateConfiguration"},
		"aws_msk_scram_secret_association has no identity": {"BatchAssociateScramSecret", "BatchDisassociateScramSecret"},
		"aws_msk_vpc_connection has no identity":           {"CreateVpcConnection", "DeleteVpcConnection", "RejectClientVpcConnection"},
	},
	Ignored: map[string][]string{
		"it reboots brokers, moves partitions or assesses a cluster, and configures nothing": {
			"CreateAssessment", "DeleteAssessment", "RebootBroker", "StartTopicReassignment", "StopTopicReassignment",
		},
	},
}

// kafkaTagged are the objects that the tag calls take and that have no
// identity.
var kafkaTagged = append(kinds("request.resourceArn", "configurations and VPC connections have no identity", "configuration/", "vpc-connection/"),
	Form{At: "request.resourceArn", Resource: "channel/", Why: "a channel's ARN does not have its cluster's, which its identity has"})
