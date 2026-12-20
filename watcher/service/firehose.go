package service

// Firehose names a delivery stream by its name, and the identity has its ARN,
// arn:aws:firehose:us-west-2:111122223333:deliverystream/name: the rules read
// the name, and so does the identity.
var firehose = Service{
	Source: "firehose.amazonaws.com",

	Rules: []Rule{
		{
			Type:     "aws_kinesis_firehose_delivery_stream",
			Identity: Fields{"arn": {{"request.deliveryStreamName", ""}}},
			Calls: []string{
				"CreateDeliveryStream", "DeleteDeliveryStream", "StartDeliveryStreamEncryption", "StopDeliveryStreamEncryption",
				"TagDeliveryStream", "UntagDeliveryStream", "UpdateDestination",
			},
			Seen: []string{"CreateDeliveryStream", "DeleteDeliveryStream", "TagDeliveryStream", "UntagDeliveryStream", "UpdateDestination"},
		},
	},
	Identities: map[string]Fields{
		"aws_kinesis_firehose_delivery_stream": {"arn": {{"arn", FirehoseStreamOfARN}}},
	},

	Ignored: map[string][]string{
		"it writes records, and configures nothing": {"PutRecord", "PutRecordBatch"},
	},
}
