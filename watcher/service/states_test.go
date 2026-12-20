package service

import "testing"

func TestStepFunctionsModel(t *testing.T) {
	const (
		arn      = "arn:aws:states:us-west-2:111122223333:"
		machine  = arn + "stateMachine:orders"
		activity = arn + "activity:approve"
		alias    = machine + ":live"
	)
	testModelled(t, states, []modelled{
		{"CreateStateMachine", `{"name":"orders","definition":"{}","roleArn":"arn:aws:iam::111122223333:role/sfn"}`,
			`{"stateMachineArn":"` + machine + `","creationDate":"Nov 20, 2026, 7:07:17 AM"}`, "sfn_state_machine arn=" + machine},
		{"UpdateStateMachine", `{"stateMachineArn":"` + machine + `","definition":"{}"}`, "", "sfn_state_machine arn=" + machine},
		{"DeleteStateMachine", `{"stateMachineArn":"` + machine + `"}`, "", "sfn_state_machine arn=" + machine},
		// The latest version is the state machine's.
		{"PublishStateMachineVersion", `{"stateMachineArn":"` + machine + `"}`, `{"stateMachineVersionArn":"` + machine + `:3"}`,
			"sfn_state_machine arn=" + machine},
		{"DeleteStateMachineVersion", `{"stateMachineVersionArn":"` + machine + `:3"}`, "", "sfn_state_machine arn=" + machine},
		{"DeleteStateMachineVersion", `{"stateMachineVersionArn":"` + alias + `"}`, "", "unnamed"},
		{"CreateStateMachineAlias", `{"name":"live","routingConfiguration":[{"stateMachineVersionArn":"` + machine + `:3","weight":100}]}`,
			`{"stateMachineAliasArn":"` + alias + `"}`, "sfn_alias arn=" + alias},
		{"UpdateStateMachineAlias", `{"stateMachineAliasArn":"` + alias + `"}`, "", "sfn_alias arn=" + alias},
		{"DeleteStateMachineAlias", `{"stateMachineAliasArn":"` + alias + `"}`, "", "sfn_alias arn=" + alias},
		{"CreateActivity", `{"name":"approve"}`, `{"activityArn":"` + activity + `"}`, "sfn_activity arn=" + activity},
		{"DeleteActivity", `{"activityArn":"` + activity + `"}`, "", "sfn_activity arn=" + activity},
		{"TagResource", `{"resourceArn":"` + machine + `","tags":[{"key":"a","value":"b"}]}`, "", "sfn_state_machine arn=" + machine},
		{"UntagResource", `{"resourceArn":"` + activity + `","tagKeys":["a"]}`, "", "sfn_activity arn=" + activity},
		{"TagResource", `{"resourceArn":"` + alias + `"}`, "", "unnamed"},
		{"StartExecution", `{"stateMachineArn":"` + machine + `"}`, "", "ignored"},
	})
}
