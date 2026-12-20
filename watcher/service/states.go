package service

// Step Functions names everything by its ARN: a state machine's is
// stateMachine:name, a version's has :number after it and an alias's :name,
// and an activity's is activity:name. A state machine's identity says which
// of its versions is the latest, so publishing or deleting a version writes
// it. Deleting a state machine deletes its aliases too, which a call names by
// nothing that a rule can read.
var states = Service{
	Source: "states.amazonaws.com",

	Rules: []Rule{
		{
			Type:     "aws_sfn_activity",
			Identity: Fields{"arn": {{"response.activityArn", ""}}},
			Calls:    []string{"CreateActivity"},
			Seen:     []string{"CreateActivity"},
		},
		{
			Type:     "aws_sfn_activity",
			Identity: Fields{"arn": {{"request.activityArn", ""}}},
			Calls:    []string{"DeleteActivity"},
			Seen:     []string{"DeleteActivity"},
		},
		{
			Type:     "aws_sfn_activity",
			Identity: Fields{"arn": {{"request.resourceArn", SFNActivityARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"TagResource"},
		},
		{
			Type:     "aws_sfn_alias",
			Identity: Fields{"arn": {{"response.stateMachineAliasArn", ""}}},
			Calls:    []string{"CreateStateMachineAlias"},
			Seen:     []string{"CreateStateMachineAlias"},
		},
		{
			Type:     "aws_sfn_alias",
			Identity: Fields{"arn": {{"request.stateMachineAliasArn", ""}}},
			Calls:    []string{"DeleteStateMachineAlias", "UpdateStateMachineAlias"},
			Seen:     []string{"DeleteStateMachineAlias", "UpdateStateMachineAlias"},
		},
		{
			Type:     "aws_sfn_state_machine",
			Identity: Fields{"arn": {{"response.stateMachineArn", ""}}},
			Calls:    []string{"CreateStateMachine"},
			Seen:     []string{"CreateStateMachine"},
		},
		{
			Type:     "aws_sfn_state_machine",
			Identity: Fields{"arn": {{"request.stateMachineArn", SFNStateMachineARN}}},
			Calls:    []string{"DeleteStateMachine", "PublishStateMachineVersion", "UpdateStateMachine"},
			Seen:     []string{"DeleteStateMachine", "UpdateStateMachine"},
		},
		{
			// Step Functions deletes the versions of a state machine that is
			// deleted by events of this name, which have the version only in
			// their resources.
			Type: "aws_sfn_state_machine",
			Identity: Fields{"arn": {
				{"request.stateMachineVersionArn", SFNStateMachineOfVersionARN}, {"resources[].ARN", SFNStateMachineOfVersionARN},
			}},
			Calls: []string{"DeleteStateMachineVersion"},
			Seen:  []string{"DeleteStateMachineVersion"},
		},
		{
			Type:     "aws_sfn_state_machine",
			Identity: Fields{"arn": {{"request.resourceArn", SFNStateMachineARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"UntagResource"},
		},
	},

	Ignored: map[string][]string{
		"it runs, stops or redrives executions, or answers or tests a task, and configures nothing": {
			"GetActivityTask", "InvokeHTTPEndpoint", "RedriveExecution", "SendTaskFailure", "SendTaskHeartbeat", "SendTaskSuccess",
			"StartExecution", "StartSyncExecution", "StopExecution", "TestState", "UpdateMapRun",
		},
	},
}
