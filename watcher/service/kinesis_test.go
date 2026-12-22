package service

import "testing"

// The calls of a capture that created, changed and destroyed one object of
// each kind, with the Terraform provider and by hand.
func TestKinesisEvents(t *testing.T) {
	testEvents(t, kinesis, map[string]string{
		"AddTagsToStream":      "kinesis_stream name=example-stream",
		"CreateStream":         "kinesis_stream name=example-stream",
		"DeleteResourcePolicy": "kinesis_resource_policy resource_arn=arn:aws:kinesis:us-west-2:111122223333:stream/example-stream",
		"DeleteStream":         "kinesis_stream name=example-stream",
		"DeregisterStreamConsumer": lines(
			"kinesis_resource_policy resource_arn=arn:aws:kinesis:us-west-2:111122223333:stream/example-stream/consumer/example-consumer:1797796421",
			"kinesis_stream_consumer arn=arn:aws:kinesis:us-west-2:111122223333:stream/example-stream/consumer/example-consumer:1797796421",
		),
		"IncreaseStreamRetentionPeriod": "kinesis_stream name=example-stream",
		"PutResourcePolicy":             "kinesis_resource_policy resource_arn=arn:aws:kinesis:us-west-2:111122223333:stream/example-stream",
		"RegisterStreamConsumer":        "kinesis_stream_consumer arn=arn:aws:kinesis:us-west-2:111122223333:stream/example-stream/consumer/example-consumer:1797796421",
		"RemoveTagsFromStream":          "kinesis_stream name=example-stream",
		"TagResource":                   "kinesis_stream_consumer arn=arn:aws:kinesis:us-west-2:111122223333:stream/example-stream/consumer/example-consumer:1797796421",
		"UntagResource":                 "kinesis_stream_consumer arn=arn:aws:kinesis:us-west-2:111122223333:stream/example-stream/consumer/example-consumer:1797796421",
	})
}

func TestKinesisModel(t *testing.T) {
	const (
		stream   = "arn:aws:kinesis:us-west-2:111122223333:stream/orders"
		consumer = stream + "/consumer/reader:1700000000"
	)
	testModelled(t, kinesis, []modelled{
		{"UpdateAccountSettings", `{"minimumThroughputBillingCommitment":{"status":"ENABLED"}}`, "", "kinesis_account_settings"},
		// A stream is named by its name or its ARN.
		{"CreateStream", `{"streamName":"orders","shardCount":1}`, "", "kinesis_stream name=orders"},
		{"IncreaseStreamRetentionPeriod", `{"streamName":"orders","retentionPeriodHours":48}`, "", "kinesis_stream name=orders"},
		{"UpdateShardCount", `{"streamARN":"` + stream + `","targetShardCount":2}`, "", "kinesis_stream name=orders"},
		{"UpdateStreamMode", `{"streamARN":"` + stream + `","streamModeDetails":{"streamMode":"ON_DEMAND"}}`, "", "kinesis_stream name=orders"},
		{"SplitShard", `{"streamName":"orders","shardToSplit":"shardId-000000000000","newStartingHashKey":"1"}`, "", "kinesis_stream name=orders"},
		{"AddTagsToStream", `{"streamARN":"` + stream + `","tags":{"a":"b"}}`, "", "kinesis_stream name=orders"},
		{"DeleteStream", `{"streamName":"orders","enforceConsumerDeletion":true}`, "", "kinesis_stream name=orders"},
		// Deleting a stream or a consumer by its ARN deletes its policy too.
		{"DeleteStream", `{"streamARN":"` + stream + `"}`, "", lines("kinesis_stream name=orders", "kinesis_resource_policy resource_arn="+stream)},
		// The ARN of a consumer is not its stream's.
		{"UpdateShardCount", `{"streamARN":"` + consumer + `"}`, "", "unnamed"},
		{"TagResource", `{"resourceARN":"` + stream + `","tags":{"a":"b"}}`, "", "kinesis_stream name=orders"},
		{"UntagResource", `{"resourceARN":"` + consumer + `","tagKeys":["a"]}`, "", "kinesis_stream_consumer arn=" + consumer},
		{"RegisterStreamConsumer", `{"streamARN":"` + stream + `","consumerName":"reader"}`,
			`{"consumer":{"consumerName":"reader","consumerARN":"` + consumer + `","consumerStatus":"CREATING"}}`, "kinesis_stream_consumer arn=" + consumer},
		{"DeregisterStreamConsumer", `{"consumerARN":"` + consumer + `"}`, "", lines(
			"kinesis_stream_consumer arn="+consumer, "kinesis_resource_policy resource_arn="+consumer,
		)},
		{"DeregisterStreamConsumer", `{"streamARN":"` + stream + `","consumerName":"reader"}`, "", "unnamed"},
		{"PutResourcePolicy", `{"resourceARN":"` + stream + `","policy":"{}"}`, "", "kinesis_resource_policy resource_arn=" + stream},
		{"DeleteResourcePolicy", `{"resourceARN":"` + consumer + `"}`, "", "kinesis_resource_policy resource_arn=" + consumer},
		{"CreateQueue", `{}`, "", "not_mapped"},
		{"PutRecords", `{"streamName":"orders"}`, "", "ignored"},
	})
}
