package service

import "testing"

const queue = "https://sqs.us-west-2.amazonaws.com/111122223333/jobs"

// The calls of a capture that created, changed and destroyed one object of
// each kind, with the Terraform provider and by hand.
func TestSQSEvents(t *testing.T) {
	testEvents(t, sqs, map[string]string{
		"CreateQueue": "sqs_queue url=https://sqs.us-west-2.amazonaws.com/111122223333/example-q",
		"DeleteQueue": lines(
			"sqs_queue url=https://sqs.us-west-2.amazonaws.com/111122223333/example-sns-q",
			"sqs_queue_policy queue_url=https://sqs.us-west-2.amazonaws.com/111122223333/example-sns-q",
			"sqs_queue_redrive_allow_policy queue_url=https://sqs.us-west-2.amazonaws.com/111122223333/example-sns-q",
			"sqs_queue_redrive_policy queue_url=https://sqs.us-west-2.amazonaws.com/111122223333/example-sns-q",
		),
		"SetQueueAttributes": lines(
			"sqs_queue url=https://sqs.us-west-2.amazonaws.com/111122223333/example-q",
			"sqs_queue_policy queue_url=https://sqs.us-west-2.amazonaws.com/111122223333/example-q",
			"sqs_queue_redrive_allow_policy queue_url=https://sqs.us-west-2.amazonaws.com/111122223333/example-q",
			"sqs_queue_redrive_policy queue_url=https://sqs.us-west-2.amazonaws.com/111122223333/example-q",
		),
		"TagQueue":   "sqs_queue url=https://sqs.us-west-2.amazonaws.com/111122223333/example-q",
		"UntagQueue": "sqs_queue url=https://sqs.us-west-2.amazonaws.com/111122223333/example-q",
	})
}

func TestSQSModel(t *testing.T) {
	testModelled(t, sqs, []modelled{
		{"CreateQueue", `{"queueName":"jobs"}`, `{"queueUrl":"` + queue + `"}`, "sqs_queue url=" + queue},
		{"DeleteQueue", `{"queueUrl":"` + queue + `"}`, "", lines(
			"sqs_queue url="+queue, "sqs_queue_policy queue_url="+queue,
			"sqs_queue_redrive_allow_policy queue_url="+queue, "sqs_queue_redrive_policy queue_url="+queue,
		)},
		{"SetQueueAttributes", `{"queueUrl":"` + queue + `","attributes":{"Policy":"{}"}}`, "", lines(
			"sqs_queue url="+queue, "sqs_queue_policy queue_url="+queue,
			"sqs_queue_redrive_allow_policy queue_url="+queue, "sqs_queue_redrive_policy queue_url="+queue,
		)},
		{"AddPermission", `{"queueUrl":"` + queue + `","label":"l"}`, "", lines("sqs_queue url="+queue, "sqs_queue_policy queue_url="+queue)},
		{"TagQueue", `{"queueUrl":"` + queue + `","tags":{"a":"b"}}`, "", "sqs_queue url=" + queue},
		// The older spellings of a URL are the same queue.
		{"UntagQueue", `{"queueUrl":"https://us-west-2.queue.amazonaws.com/111122223333/jobs"}`, "", "sqs_queue url=" + queue},
		{"TagQueue", `{"queueUrl":"https://queue.amazonaws.com/111122223333/jobs"}`, "", "sqs_queue url=https://sqs.us-east-1.amazonaws.com/111122223333/jobs"},
		{"TagQueue", `{"queueUrl":"https://sqs.cn-north-1.amazonaws.com.cn/111122223333/jobs"}`, "", "sqs_queue url=https://sqs.cn-north-1.amazonaws.com/111122223333/jobs"},
		// Not a queue's URL.
		{"TagQueue", `{"queueUrl":"https://sqs.example.com/111122223333/jobs"}`, "", "unnamed"},
		{"TagQueue", `{"queueUrl":"jobs"}`, "", "unnamed"},
		{"SendMessage", `{"queueUrl":"` + queue + `"}`, "", "ignored"},
		{"PurgeQueue", `{"queueUrl":"` + queue + `"}`, "", "ignored"},
	})
}

// An identity has the URL as the queue's state has it, in any spelling.
func TestSQSIdentity(t *testing.T) {
	for url, want := range map[string]string{
		queue: queue,
		"https://us-west-2.queue.amazonaws.com/111122223333/jobs": queue,
		"http://sqs.us-west-2.amazonaws.com/111122223333/jobs":    queue,
		"https://queue.amazonaws.com/111122223333/jobs":           "https://sqs.us-east-1.amazonaws.com/111122223333/jobs",
		"https://sqs.us-west-2.amazonaws.com/111122223333/a/b":    "",
		"https://sqs.us-west-2.amazonaws.com/1111/jobs":           "",
		"https://evil.example/111122223333/jobs":                  "",
		"https://sqs.us-west-2.amazonaws.com.evil/111122223333/q": "",
	} {
		got := Default.Identity("aws_sqs_queue_policy", map[string]any{"queue_url": url})["queue_url"]
		if got != want {
			t.Errorf("%s: %q, want %q", url, got, want)
		}
	}
}
