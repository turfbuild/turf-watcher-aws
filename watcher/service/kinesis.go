package service

// Kinesis Data Streams takes a stream by its name or by its ARN,
// arn:aws:kinesis:us-west-2:111122223333:stream/name, and a stream's
// identity has its name. A consumer is named by its ARN, which is its stream's
// with consumer/name:time after it; the time is when it was registered, so a
// call that names a consumer by its stream and its name names no identity.
// Deleting a stream with its consumers takes them along by nothing that a rule
// can read. A resource policy's identity is the ARN of its stream or consumer
// as the configuration gives it, and the policy goes with what it is on: a
// call that deletes a stream or a consumer by its ARN names its policy too.
var kinesis = Service{
	Source: "kinesis.amazonaws.com",

	Rules: []Rule{
		{
			Type:     "aws_kinesis_account_settings",
			Identity: Fields{},
			Calls:    []string{"UpdateAccountSettings"},
		},
		{
			Type:     "aws_kinesis_resource_policy",
			Identity: Fields{"resource_arn": {{"request.resourceARN", ""}}},
			Calls:    []string{"DeleteResourcePolicy", "PutResourcePolicy"},
			Seen:     []string{"DeleteResourcePolicy", "PutResourcePolicy"},
		},
		{
			Type:     "aws_kinesis_resource_policy",
			Identity: Fields{"resource_arn": {{"request.streamARN", KinesisStreamARN}}},
			Calls:    []string{"DeleteStream"},
		},
		{
			Type:     "aws_kinesis_resource_policy",
			Identity: Fields{"resource_arn": {{"request.consumerARN", KinesisConsumerARN}}},
			Calls:    []string{"DeregisterStreamConsumer"},
			Seen:     []string{"DeregisterStreamConsumer"},
		},
		{
			Type:     "aws_kinesis_stream",
			Identity: Fields{"name": {{"request.streamName", ""}, {"request.streamARN", KinesisStreamOfARN}}},
			Calls: []string{
				"AddTagsToStream", "CreateStream", "DecreaseStreamRetentionPeriod", "DeleteStream", "DisableEnhancedMonitoring",
				"EnableEnhancedMonitoring", "IncreaseStreamRetentionPeriod", "MergeShards", "RemoveTagsFromStream", "SplitShard",
				"StartStreamEncryption", "StopStreamEncryption", "UpdateMaxRecordSize", "UpdateShardCount", "UpdateStreamMode",
				"UpdateStreamRecordDistributionStrategy", "UpdateStreamWarmThroughput",
			},
			Seen: []string{"AddTagsToStream", "CreateStream", "DeleteStream", "IncreaseStreamRetentionPeriod", "RemoveTagsFromStream"},
		},
		{
			Type:     "aws_kinesis_stream",
			Identity: Fields{"name": {{"request.resourceARN", KinesisStreamOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_kinesis_stream_consumer",
			Identity: Fields{"arn": {{"response.consumer.consumerARN", KinesisConsumerARN}}},
			Calls:    []string{"RegisterStreamConsumer"},
			Seen:     []string{"RegisterStreamConsumer"},
		},
		{
			Type:     "aws_kinesis_stream_consumer",
			Identity: Fields{"arn": {{"request.consumerARN", KinesisConsumerARN}}},
			Calls:    []string{"DeregisterStreamConsumer"},
			Seen:     []string{"DeregisterStreamConsumer"},
		},
		{
			Type:     "aws_kinesis_stream_consumer",
			Identity: Fields{"arn": {{"request.resourceARN", KinesisConsumerARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"TagResource", "UntagResource"},
		},
	},
	Unnamed: map[string][]Form{
		"DeregisterStreamConsumer": {{At: "request.consumerName", Why: "it names the consumer by its stream and its name, and its ARN has the time it was registered"}},
	},

	NotMapped: map[string][]string{
		"no resource type manages a channel or a queue": {
			"CreateChannel", "CreateQueue", "DeleteChannel", "DeleteQueue", "UpdateChannel", "UpdateQueue",
		},
	},
	Ignored: map[string][]string{
		"it writes, acknowledges or redelivers records, and configures nothing": {
			"AcknowledgeDeadLetterQueueRecords", "AcknowledgeQueueRecords", "PutRecord", "PutRecords",
			"RestoreDeadLetterQueueRecords", "UpdateDeadLetterQueueRecordsVisibility", "UpdateQueueRecordsVisibility",
		},
		"it is a permission and not a call": {"InjectApiError"},
	},
}
