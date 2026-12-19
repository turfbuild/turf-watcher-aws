package service

import "testing"

const queue = "https://sqs.us-west-2.amazonaws.com/111122223333/jobs"

// jobs is how the rules read queue: its account and name. The region is the
// call's.
const jobs = "111122223333/jobs"

// The calls of a capture that created, changed and destroyed one object of
// each kind, with the Terraform provider and by hand.
func TestSQSEvents(t *testing.T) {
	testEvents(t, sqs, map[string]string{
		"CreateQueue": "sqs_queue url=111122223333/example-q",
		"DeleteQueue": lines(
			"sqs_queue url=111122223333/example-sns-q",
			"sqs_queue_policy queue_url=111122223333/example-sns-q",
			"sqs_queue_redrive_allow_policy queue_url=111122223333/example-sns-q",
			"sqs_queue_redrive_policy queue_url=111122223333/example-sns-q",
		),
		"SetQueueAttributes": lines(
			"sqs_queue url=111122223333/example-q",
			"sqs_queue_policy queue_url=111122223333/example-q",
			"sqs_queue_redrive_allow_policy queue_url=111122223333/example-q",
			"sqs_queue_redrive_policy queue_url=111122223333/example-q",
		),
		"TagQueue":   "sqs_queue url=111122223333/example-q",
		"UntagQueue": "sqs_queue url=111122223333/example-q",
	})
}

func TestSQSModel(t *testing.T) {
	testModelled(t, sqs, []modelled{
		{"CreateQueue", `{"queueName":"jobs"}`, `{"queueUrl":"` + queue + `"}`, "sqs_queue url=" + jobs},
		{"DeleteQueue", `{"queueUrl":"` + queue + `"}`, "", lines(
			"sqs_queue url="+jobs, "sqs_queue_policy queue_url="+jobs,
			"sqs_queue_redrive_allow_policy queue_url="+jobs, "sqs_queue_redrive_policy queue_url="+jobs,
		)},
		{"SetQueueAttributes", `{"queueUrl":"` + queue + `","attributes":{"Policy":"{}"}}`, "", lines(
			"sqs_queue url="+jobs, "sqs_queue_policy queue_url="+jobs,
			"sqs_queue_redrive_allow_policy queue_url="+jobs, "sqs_queue_redrive_policy queue_url="+jobs,
		)},
		{"AddPermission", `{"queueUrl":"` + queue + `","label":"l"}`, "", lines("sqs_queue url="+jobs, "sqs_queue_policy queue_url="+jobs)},
		{"TagQueue", `{"queueUrl":"` + queue + `","tags":{"a":"b"}}`, "", "sqs_queue url=" + jobs},
		// The older spellings of a URL are the same queue.
		{"UntagQueue", `{"queueUrl":"https://us-west-2.queue.amazonaws.com/111122223333/jobs"}`, "", "sqs_queue url=" + jobs},
		{"TagQueue", `{"queueUrl":"https://queue.amazonaws.com/111122223333/jobs"}`, "", "sqs_queue url=" + jobs},
		{"TagQueue", `{"queueUrl":"https://sqs.cn-north-1.amazonaws.com.cn/111122223333/jobs"}`, "", "sqs_queue url=" + jobs},
		// And so are those of FIPS, dual-stack and VPC endpoints, of other
		// partitions, and a URL with a slash at its end.
		{"TagQueue", `{"queueUrl":"https://sqs-fips.us-west-2.amazonaws.com/111122223333/jobs"}`, "", "sqs_queue url=" + jobs},
		{"TagQueue", `{"queueUrl":"https://sqs.us-west-2.api.aws/111122223333/jobs"}`, "", "sqs_queue url=" + jobs},
		{"TagQueue", `{"queueUrl":"https://vpce-0123-abcd.sqs.us-west-2.vpce.amazonaws.com/111122223333/jobs"}`, "", "sqs_queue url=" + jobs},
		{"TagQueue", `{"queueUrl":"https://sqs.us-iso-east-1.c2s.ic.gov/111122223333/jobs"}`, "", "sqs_queue url=" + jobs},
		{"TagQueue", `{"queueUrl":"` + queue + `/"}`, "", "sqs_queue url=" + jobs},
		// Not a queue's URL.
		{"TagQueue", `{"queueUrl":"https://sqs.example.com/111122223333/jobs"}`, "", "unnamed"},
		{"TagQueue", `{"queueUrl":"jobs"}`, "", "unnamed"},
		{"SendMessage", `{"queueUrl":"` + queue + `"}`, "", "ignored"},
		{"PurgeQueue", `{"queueUrl":"` + queue + `"}`, "", "ignored"},
	})
}

// An identity has the URL as the queue's state has it, in any spelling. Its
// region is the index's to read.
func TestSQSIdentity(t *testing.T) {
	for url, want := range map[string]string{
		queue: jobs,
		"https://us-west-2.queue.amazonaws.com/111122223333/jobs":                   jobs,
		"http://sqs.us-west-2.amazonaws.com/111122223333/jobs":                      jobs,
		"https://queue.amazonaws.com/111122223333/jobs":                             jobs,
		"https://sqs-fips.us-east-1.amazonaws.com/111122223333/jobs":                jobs,
		"https://sqs.us-east-1.api.aws/111122223333/jobs":                           jobs,
		"https://vpce-0123-abcd.sqs.us-east-1.vpce.amazonaws.com/111122223333/jobs": jobs,
		"https://sqs.us-isob-east-1.sc2s.sgov.gov/111122223333/jobs/":               jobs,
		"https://sqs.example.com/111122223333/jobs":                                 "",
		"https://sqs.useast1.amazonaws.com/111122223333/jobs":                       "",
		"https://sqs.us-west-2.amazonaws.com/111122223333/a/b":                      "",
		"https://sqs.us-west-2.amazonaws.com/1111/jobs":                             "",
		"https://evil.example/111122223333/jobs":                                    "",
		"https://sqs.us-west-2.amazonaws.com.evil/111122223333/q":                   "",
	} {
		got := Default.Identity("aws_sqs_queue_policy", map[string]any{"queue_url": url})["queue_url"]
		if got != want {
			t.Errorf("%s: %q, want %q", url, got, want)
		}
	}
}
