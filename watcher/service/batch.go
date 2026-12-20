package service

import "slices"

// Batch takes a job queue by its name or its ARN, job-queue/name, and a job
// definition by name:revision or its ARN, job-definition/name:revision. The
// tag calls are recorded with resource-arn, the name in their URL. Their
// identities have the ARN, and are compared by the name, or the name and
// revision, in it. Registering a job definition that has a name already makes
// a new revision, and so a new object; the revision before it is as it was.
var batch = Service{
	Source: "batch.amazonaws.com",

	Rules: []Rule{
		{
			Type:     "aws_batch_job_definition",
			Identity: Fields{"arn": {{"response.jobDefinitionArn", BatchJobDefinition}}},
			Calls:    []string{"RegisterJobDefinition"},
			Seen:     []string{"RegisterJobDefinition"},
		},
		{
			Type:     "aws_batch_job_definition",
			Identity: Fields{"arn": {{"request.jobDefinition", BatchJobDefinition}}},
			Calls:    []string{"DeregisterJobDefinition"},
			Seen:     []string{"DeregisterJobDefinition"},
		},
		{
			Type:     "aws_batch_job_definition",
			Identity: Fields{"arn": {{"request.resource-arn", BatchJobDefinitionOfARN}, {"request.resourceArn", BatchJobDefinitionOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"TagResource"},
		},
		{
			Type:     "aws_batch_job_queue",
			Identity: Fields{"arn": {{"request.jobQueueName", ""}}},
			Calls:    []string{"CreateJobQueue"},
			Seen:     []string{"CreateJobQueue"},
		},
		{
			Type:     "aws_batch_job_queue",
			Identity: Fields{"arn": {{"request.jobQueue", BatchJobQueue}}},
			Calls:    []string{"DeleteJobQueue", "UpdateJobQueue"},
			Seen:     []string{"DeleteJobQueue", "UpdateJobQueue"},
		},
		{
			Type:     "aws_batch_job_queue",
			Identity: Fields{"arn": {{"request.resource-arn", BatchJobQueueOfARN}, {"request.resourceArn", BatchJobQueueOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"UntagResource"},
		},
	},
	Identities: map[string]Fields{
		"aws_batch_job_definition": {"arn": {{"arn", BatchJobDefinitionOfARN}}},
		"aws_batch_job_queue":      {"arn": {{"arn", BatchJobQueueOfARN}}},
	},
	Unnamed: map[string][]Form{
		"TagResource":   batchTagged,
		"UntagResource": batchTagged,
	},

	NotMapped: map[string][]string{
		"aws_batch_compute_environment has no identity": {"CreateComputeEnvironment", "DeleteComputeEnvironment", "UpdateComputeEnvironment"},
		"aws_batch_scheduling_policy has no identity":   {"CreateSchedulingPolicy", "DeleteSchedulingPolicy", "UpdateSchedulingPolicy"},
		"no resource type manages a consumable resource, a quota share or a service environment": {
			"CreateConsumableResource", "CreateQuotaShare", "CreateServiceEnvironment", "DeleteConsumableResource",
			"DeleteQuotaShare", "DeleteServiceEnvironment", "UpdateConsumableResource", "UpdateQuotaShare",
			"UpdateServiceEnvironment",
		},
	},
	Ignored: map[string][]string{
		"it submits, changes, cancels or ends jobs, which no configuration holds": {
			"CancelJob", "CancelJobs", "SubmitJob", "SubmitServiceJob", "TerminateJob", "TerminateJobs", "TerminateServiceJob",
			"TerminateServiceJobs", "UpdateServiceJob",
		},
	},
}

// batchTagged are the objects that the tag calls take and that have no
// identity, at the place where they are recorded and at the model's.
var batchTagged = slices.Concat(batchTaggedAt("request.resource-arn"), batchTaggedAt("request.resourceArn"))

func batchTaggedAt(at string) []Form {
	return append(
		kinds(at, "compute environments, scheduling policies and jobs have no identity",
			"compute-environment/", "scheduling-policy/", "job/", "service-job/"),
		kinds(at, "no resource type manages a consumable resource, a quota share or a service environment",
			"consumable-resource/", "job-queue/*/quota-share/", "service-environment/")...)
}
