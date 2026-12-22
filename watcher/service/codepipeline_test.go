package service

import "testing"

// The calls of a capture that created, changed and destroyed one object of
// each kind, with the Terraform provider and by hand.
func TestCodePipelineEvents(t *testing.T) {
	testEvents(t, codepipeline, map[string]string{
		"CreatePipeline":        "codepipeline name=example-pipeline",
		"CreatePipeline failed": "unnamed",
		"DeletePipeline":        "codepipeline name=example-pipeline",
		"TagResource":           "codepipeline name=example-pipeline",
		"UntagResource":         "codepipeline name=example-pipeline",
		"UpdatePipeline":        "codepipeline name=example-pipeline",
	})
}

func TestCodePipelineModel(t *testing.T) {
	const (
		arn     = "arn:aws:codepipeline:us-west-2:111122223333:"
		webhook = arn + "webhook:on-push"
	)
	testModelled(t, codepipeline, []modelled{
		{"CreatePipeline", `{"pipeline":{"name":"deploy","roleArn":"arn:aws:iam::111122223333:role/cp","stages":[]}}`, "", "codepipeline name=deploy"},
		{"UpdatePipeline", `{"pipeline":{"name":"deploy","version":2}}`, "", "codepipeline name=deploy"},
		{"DeletePipeline", `{"name":"deploy"}`, "", "codepipeline name=deploy"},
		// A pipeline's ARN is its name after the account.
		{"TagResource", `{"resourceArn":"` + arn + `deploy","tags":[{"key":"a","value":"b"}]}`, "", "codepipeline name=deploy"},
		{"UntagResource", `{"resourceArn":"` + webhook + `","tagKeys":["a"]}`, "", "codepipeline_webhook arn=on-push"},
		{"TagResource", `{"resourceArn":"` + arn + `actiontype:Custom/Build/Tool/1"}`, "", "unnamed"},
		{"PutWebhook", `{"webhook":{"name":"on-push","targetPipeline":"deploy","targetAction":"Source"}}`,
			`{"webhook":{"url":"https://example.com/w","arn":"` + webhook + `"}}`, "codepipeline_webhook arn=on-push"},
		{"DeleteWebhook", `{"name":"on-push"}`, "", "codepipeline_webhook arn=on-push"},
		{"RegisterWebhookWithThirdParty", `{"webhookName":"on-push"}`, "", "codepipeline_webhook arn=on-push"},
		{"CreateCustomActionType", `{"category":"Build","provider":"Tool","version":"1"}`, "", "not_mapped"},
		{"StartPipelineExecution", `{"name":"deploy"}`, "", "ignored"},
		{"DisableStageTransition", `{"pipelineName":"deploy","stageName":"Deploy","transitionType":"Inbound","reason":"freeze"}`, "", "ignored"},
	})
}

func TestCodePipelineIdentity(t *testing.T) {
	if got := Default.Identity("aws_codepipeline_webhook", map[string]any{"arn": "arn:aws:codepipeline:us-west-2:111122223333:webhook:on-push"}); got["arn"] != "on-push" {
		t.Errorf("%v", got)
	}
}
