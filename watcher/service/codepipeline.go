package service

// CodePipeline names a pipeline by its name, and its ARN is the name after the
// account, with nothing before it. A webhook is named by its name, and its
// identity has its ARN, webhook:name, compared by the name in it. Stage
// transitions, approvals and executions are a pipeline's state, which no
// configuration holds.
var codepipeline = Service{
	Source: "codepipeline.amazonaws.com",

	Rules: []Rule{
		{
			Type:     "aws_codepipeline",
			Identity: Fields{"name": {{"request.pipeline.name", ""}}},
			Calls:    []string{"CreatePipeline", "UpdatePipeline"},
			Seen:     []string{"CreatePipeline", "UpdatePipeline"},
		},
		{
			Type:     "aws_codepipeline",
			Identity: Fields{"name": {{"request.name", ""}}},
			Calls:    []string{"DeletePipeline"},
			Seen:     []string{"DeletePipeline"},
		},
		{
			Type:     "aws_codepipeline",
			Identity: Fields{"name": {{"request.resourceArn", CodePipelineOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_codepipeline_webhook",
			Identity: Fields{"arn": {{"request.webhook.name", ""}}},
			Calls:    []string{"PutWebhook"},
		},
		{
			Type:     "aws_codepipeline_webhook",
			Identity: Fields{"arn": {{"request.name", ""}}},
			Calls:    []string{"DeleteWebhook"},
		},
		{
			// It registers the webhook with GitHub, or no longer.
			Type:     "aws_codepipeline_webhook",
			Identity: Fields{"arn": {{"request.webhookName", ""}}},
			Calls:    []string{"DeregisterWebhookWithThirdParty", "RegisterWebhookWithThirdParty"},
		},
		{
			Type:     "aws_codepipeline_webhook",
			Identity: Fields{"arn": {{"request.resourceArn", CodePipelineWebhookOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
	},
	Identities: map[string]Fields{
		"aws_codepipeline_webhook": {"arn": {{"arn", CodePipelineWebhookOfARN}}},
	},
	Unnamed: map[string][]Form{
		"TagResource":   codepipelineTagged,
		"UntagResource": codepipelineTagged,
	},

	NotMapped: map[string][]string{
		"aws_codepipeline_custom_action_type has no identity":             {"CreateCustomActionType", "DeleteCustomActionType"},
		"no resource type manages an action type that a third party owns": {"UpdateActionType"},
	},
	Ignored: map[string][]string{
		"it runs, retries, stops or rolls back an execution, or approves, polls for or answers a job, and configures nothing": {
			"AcknowledgeJob", "AcknowledgeThirdPartyJob", "OverrideStageCondition", "PollForJobs", "PollForThirdPartyJobs",
			"PutActionRevision", "PutApprovalResult", "PutJobFailureResult", "PutJobSuccessResult", "PutThirdPartyJobFailureResult",
			"PutThirdPartyJobSuccessResult", "RetryStageExecution", "RollbackStage", "StartPipelineExecution", "StopPipelineExecution",
		},
		"it turns a stage's transition off or on, which no configuration holds": {"DisableStageTransition", "EnableStageTransition"},
	},
}

// codepipelineTagged are the objects that the tag calls take and that have no
// identity.
var codepipelineTagged = kinds("request.resourceArn", "aws_codepipeline_custom_action_type has no identity", "actiontype:*")
