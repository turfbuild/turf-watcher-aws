package service

import "testing"

func TestMSKModel(t *testing.T) {
	const (
		arn        = "arn:aws:kafka:us-west-2:111122223333:"
		cluster    = arn + "cluster/events/0b1c2d3e-4f50-6172-8394-a5b6c7d8e9f0-2"
		replicator = arn + "replicator/copy/0b1c2d3e-4f50-6172-8394-a5b6c7d8e9f1"
		channel    = arn + "channel/events/0b1c2d3e/orders-to-s3/4f50"
	)
	testModelled(t, kafka, []modelled{
		{"CreateCluster", `{"clusterName":"events","kafkaVersion":"3.6.0","numberOfBrokerNodes":3}`, `{"clusterArn":"` + cluster + `","clusterName":"events"}`,
			"msk_cluster arn=" + cluster},
		// A cluster made by the second API may be of either type.
		{"CreateClusterV2", `{"clusterName":"events","serverless":{}}`, `{"clusterArn":"` + cluster + `"}`, lines(
			"msk_cluster arn="+cluster, "msk_serverless_cluster arn="+cluster,
		)},
		{"UpdateBrokerCount", `{"clusterArn":"` + cluster + `","currentVersion":"K1","targetNumberOfBrokerNodes":6}`, "", "msk_cluster arn=" + cluster},
		{"UpdateSecurity", `{"clusterArn":"` + cluster + `","currentVersion":"K1"}`, "", "msk_cluster arn=" + cluster},
		// Deleting a cluster deletes its topics and channels.
		{"DeleteCluster", `{"clusterArn":"` + cluster + `"}`, "", lines(
			"+msk_channel cluster_arn="+cluster, "+msk_topic cluster_arn="+cluster, "msk_cluster arn="+cluster, "msk_serverless_cluster arn="+cluster,
		)},
		{"TagResource", `{"resourceArn":"` + cluster + `","tags":{"a":"b"}}`, "", lines("msk_cluster arn="+cluster, "msk_serverless_cluster arn="+cluster)},
		{"UntagResource", `{"resourceArn":"` + replicator + `","tagKeys":["a"]}`, "", "msk_replicator arn=" + replicator},
		{"TagResource", `{"resourceArn":"` + arn + `configuration/base/0b1c-1"}`, "", "unnamed"},
		{"TagResource", `{"resourceArn":"` + channel + `"}`, "", "unnamed"},
		{"CreateReplicator", `{"replicatorName":"copy"}`, `{"replicatorArn":"` + replicator + `"}`, "msk_replicator arn=" + replicator},
		{"UpdateReplicationInfo", `{"replicatorArn":"` + replicator + `","currentVersion":"1"}`, "", "msk_replicator arn=" + replicator},
		{"DeleteReplicator", `{"replicatorArn":"` + replicator + `"}`, "", "msk_replicator arn=" + replicator},
		{"CreateTopic", `{"clusterArn":"` + cluster + `","topicName":"orders","partitionCount":3,"replicationFactor":3}`, "",
			"msk_topic cluster_arn=" + cluster + " name=orders"},
		{"UpdateTopic", `{"clusterArn":"` + cluster + `","topicName":"orders","partitionCount":6}`, "", "msk_topic cluster_arn=" + cluster + " name=orders"},
		{"DeleteTopic", `{"clusterArn":"` + cluster + `","topicName":"orders"}`, "", "msk_topic cluster_arn=" + cluster + " name=orders"},
		{"CreateChannel", `{"clusterArn":"` + cluster + `","channelName":"orders-to-s3"}`, `{"channelArn":"` + channel + `"}`,
			"msk_channel arn=" + channel + " cluster_arn=" + cluster},
		{"UpdateChannel", `{"clusterArn":"` + cluster + `","channelArn":"` + channel + `"}`, "", "msk_channel arn=" + channel + " cluster_arn=" + cluster},
		{"PutClusterPolicy", `{"clusterArn":"` + cluster + `","policy":"{}"}`, "", "not_mapped"},
		{"RebootBroker", `{"clusterArn":"` + cluster + `","brokerIds":["1"]}`, "", "ignored"},
	})
}
