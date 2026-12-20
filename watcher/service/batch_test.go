package service

import "testing"

func TestBatchModel(t *testing.T) {
	const (
		arn        = "arn:aws:batch:us-west-2:111122223333:"
		queue      = arn + "job-queue/nightly"
		definition = arn + "job-definition/report:3"
	)
	testModelled(t, batch, []modelled{
		{"RegisterJobDefinition", `{"jobDefinitionName":"report","type":"container"}`,
			`{"jobDefinitionName":"report","jobDefinitionArn":"` + definition + `","revision":3}`, "batch_job_definition arn=report:3"},
		// A job definition is named by name:revision or by its ARN.
		{"DeregisterJobDefinition", `{"jobDefinition":"report:3"}`, "", "batch_job_definition arn=report:3"},
		{"DeregisterJobDefinition", `{"jobDefinition":"` + definition + `"}`, "", "batch_job_definition arn=report:3"},
		{"DeregisterJobDefinition", `{"jobDefinition":"report"}`, "", "unnamed"},
		{"TagResource", `{"resourceArn":"` + definition + `","tags":{"a":"b"}}`, "", "batch_job_definition arn=report:3"},
		{"CreateJobQueue", `{"jobQueueName":"nightly","priority":1}`, `{"jobQueueName":"nightly","jobQueueArn":"` + queue + `"}`, "batch_job_queue arn=nightly"},
		// A job queue is named by its name or its ARN.
		{"UpdateJobQueue", `{"jobQueue":"nightly","state":"DISABLED"}`, "", "batch_job_queue arn=nightly"},
		{"DeleteJobQueue", `{"jobQueue":"` + queue + `"}`, "", "batch_job_queue arn=nightly"},
		{"UntagResource", `{"resourceArn":"` + queue + `","tagKeys":["a"]}`, "", "batch_job_queue arn=nightly"},
		{"TagResource", `{"resourceArn":"` + arn + `compute-environment/ce-1"}`, "", "unnamed"},
		// As CloudTrail records the tag calls, with resource-arn.
		{"TagResource", `{"resource-arn":"` + definition + `","tags":{"a":"b"}}`, "", "batch_job_definition arn=report:3"},
		{"UntagResource", `{"resource-arn":"` + queue + `","tagKeys":["a"]}`, "", "batch_job_queue arn=nightly"},
		{"TagResource", `{"resource-arn":"` + arn + `compute-environment/ce-1"}`, "", "unnamed"},
		{"CreateComputeEnvironment", `{"computeEnvironmentName":"ce-1"}`, "", "not_mapped"},
		{"SubmitJob", `{"jobQueue":"nightly","jobDefinition":"report:3"}`, "", "ignored"},
	})
}

// An identity has the ARN, and is compared by what follows its kind.
func TestBatchIdentity(t *testing.T) {
	const arn = "arn:aws:batch:us-west-2:111122223333:"
	for typ, want := range map[string]map[string]string{
		"aws_batch_job_definition": {arn + "job-definition/report:3": "report:3", arn + "job-queue/report": ""},
		"aws_batch_job_queue":      {arn + "job-queue/nightly": "nightly", arn + "job-definition/nightly:1": ""},
	} {
		for id, w := range want {
			if got := Default.Identity(typ, map[string]any{"arn": id})["arn"]; got != w {
				t.Errorf("%s %s: %q, want %q", typ, id, got, w)
			}
		}
	}
}
