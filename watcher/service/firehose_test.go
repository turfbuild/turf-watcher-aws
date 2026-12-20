package service

import "testing"

// The calls of a capture that created, changed and destroyed one object of
// each kind, with the Terraform provider and by hand.
func TestFirehoseEvents(t *testing.T) {
	testEvents(t, firehose, map[string]string{
		"CreateDeliveryStream":        "kinesis_firehose_delivery_stream arn=example-delivery",
		"CreateDeliveryStream failed": "kinesis_firehose_delivery_stream arn=example-delivery",
		"DeleteDeliveryStream":        "kinesis_firehose_delivery_stream arn=example-delivery",
		"TagDeliveryStream":           "kinesis_firehose_delivery_stream arn=example-delivery",
		"UntagDeliveryStream":         "kinesis_firehose_delivery_stream arn=example-delivery",
		"UpdateDestination":           "kinesis_firehose_delivery_stream arn=example-delivery",
	})
}

func TestFirehoseModel(t *testing.T) {
	testModelled(t, firehose, []modelled{
		{"CreateDeliveryStream", `{"deliveryStreamName":"logs","deliveryStreamType":"DirectPut"}`,
			`{"deliveryStreamARN":"arn:aws:firehose:us-west-2:111122223333:deliverystream/logs"}`, "kinesis_firehose_delivery_stream arn=logs"},
		{"UpdateDestination", `{"deliveryStreamName":"logs","currentDeliveryStreamVersionId":"1","destinationId":"destinationId-000000000001"}`, "",
			"kinesis_firehose_delivery_stream arn=logs"},
		{"StartDeliveryStreamEncryption", `{"deliveryStreamName":"logs"}`, "", "kinesis_firehose_delivery_stream arn=logs"},
		{"TagDeliveryStream", `{"deliveryStreamName":"logs","tags":[{"key":"a","value":"b"}]}`, "", "kinesis_firehose_delivery_stream arn=logs"},
		{"DeleteDeliveryStream", `{"deliveryStreamName":"logs","allowForceDelete":false}`, "", "kinesis_firehose_delivery_stream arn=logs"},
		{"PutRecordBatch", `{"deliveryStreamName":"logs"}`, "", "ignored"},
	})
}

// The identity has the ARN, and is compared by the name in it.
func TestFirehoseIdentity(t *testing.T) {
	for arn, want := range map[string]string{
		"arn:aws:firehose:us-west-2:111122223333:deliverystream/logs": "logs",
		"arn:aws:kinesis:us-west-2:111122223333:stream/logs":          "",
		"logs": "",
	} {
		if got := Default.Identity("aws_kinesis_firehose_delivery_stream", map[string]any{"arn": arn})["arn"]; got != want {
			t.Errorf("%s: %q, want %q", arn, got, want)
		}
	}
}
