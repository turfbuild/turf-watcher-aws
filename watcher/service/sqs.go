package service

// SQS names a queue by its URL, and so do the identities. A URL has the host
// of any of SQS's endpoints, so the rules read its account and name, and the
// region is the call's; an identity's region is the one in its host. A
// queue's policy and its two redrive policies are attributes of the queue, and
// SetQueueAttributes writes any of them: it is matched to all four types,
// since a call names the attributes it sets only in values.
var sqs = Service{
	Source: "sqs.amazonaws.com",

	Rules: []Rule{
		{
			Type:     "aws_sqs_queue",
			Identity: Fields{"url": {{"response.queueUrl", QueueURL}}},
			Calls:    []string{"CreateQueue"},
			Seen:     []string{"CreateQueue"},
		},
		{
			Type:     "aws_sqs_queue",
			Identity: Fields{"url": {{"request.queueUrl", QueueURL}}},
			Calls:    []string{"AddPermission", "DeleteQueue", "RemovePermission", "SetQueueAttributes", "TagQueue", "UntagQueue"},
			Seen:     []string{"DeleteQueue", "SetQueueAttributes", "TagQueue", "UntagQueue"},
		},
		{
			// A permission is a statement in the queue's policy.
			Type:     "aws_sqs_queue_policy",
			Identity: Fields{"queue_url": {{"request.queueUrl", QueueURL}}},
			Calls:    []string{"AddPermission", "DeleteQueue", "RemovePermission", "SetQueueAttributes"},
			Seen:     []string{"DeleteQueue", "SetQueueAttributes"},
		},
		{
			Type:     "aws_sqs_queue_redrive_policy",
			Identity: Fields{"queue_url": {{"request.queueUrl", QueueURL}}},
			Calls:    []string{"DeleteQueue", "SetQueueAttributes"},
			Seen:     []string{"DeleteQueue", "SetQueueAttributes"},
		},
		{
			Type:     "aws_sqs_queue_redrive_allow_policy",
			Identity: Fields{"queue_url": {{"request.queueUrl", QueueURL}}},
			Calls:    []string{"DeleteQueue", "SetQueueAttributes"},
			Seen:     []string{"DeleteQueue", "SetQueueAttributes"},
		},
	},
	Identities: map[string]Fields{
		"aws_sqs_queue":                      {"url": {{"url", QueueURL}}},
		"aws_sqs_queue_policy":               {"queue_url": {{"queue_url", QueueURL}}},
		"aws_sqs_queue_redrive_policy":       {"queue_url": {{"queue_url", QueueURL}}},
		"aws_sqs_queue_redrive_allow_policy": {"queue_url": {{"queue_url", QueueURL}}},
	},

	Ignored: map[string][]string{
		"it moves messages and configures nothing": {
			"CancelMessageMoveTask", "ChangeMessageVisibility", "ChangeMessageVisibilityBatch", "DeleteMessage",
			"DeleteMessageBatch", "PurgeQueue", "SendMessage", "SendMessageBatch", "StartMessageMoveTask",
		},
	},
}
