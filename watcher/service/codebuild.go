package service

// CodeBuild names a project by its name or its ARN, project/name, and its
// identity has the ARN, compared by the name in it. CloudTrail records the
// ARN in a project's calls, though the call was given the name. A fleet, a
// report group and a source credential are named by their ARNs, and a
// resource policy by the ARN of its project or report group. CodeBuild has no
// tag calls: a project's, fleet's or report group's tags go in its update.
var codebuild = Service{
	Source: "codebuild.amazonaws.com",

	Rules: []Rule{
		{
			Type:     "aws_codebuild_fleet",
			Identity: Fields{"arn": {{"response.fleet.arn", ""}}},
			Calls:    []string{"CreateFleet"},
		},
		{
			Type:     "aws_codebuild_fleet",
			Identity: Fields{"arn": {{"request.arn", ""}}},
			Calls:    []string{"DeleteFleet", "UpdateFleet"},
		},
		{
			Type:     "aws_codebuild_project",
			Identity: Fields{"arn": {{"request.name", CodeBuildProject}}},
			Calls:    []string{"CreateProject", "DeleteProject", "UpdateProject"},
			Seen:     []string{"CreateProject", "DeleteProject", "UpdateProject"},
		},
		{
			Type:     "aws_codebuild_project",
			Identity: Fields{"arn": {{"request.projectArn", CodeBuildProjectOfARN}}},
			Calls:    []string{"UpdateProjectVisibility"},
		},
		{
			Type:     "aws_codebuild_report_group",
			Identity: Fields{"arn": {{"response.reportGroup.arn", ""}}},
			Calls:    []string{"CreateReportGroup"},
			Seen:     []string{"CreateReportGroup"},
		},
		{
			Type:     "aws_codebuild_report_group",
			Identity: Fields{"arn": {{"request.arn", ""}}},
			Calls:    []string{"DeleteReportGroup", "UpdateReportGroup"},
			Seen:     []string{"DeleteReportGroup", "UpdateReportGroup"},
		},
		{
			Type:     "aws_codebuild_resource_policy",
			Identity: Fields{"resource_arn": {{"request.resourceArn", ""}}},
			Calls:    []string{"DeleteResourcePolicy", "PutResourcePolicy"},
			Seen:     []string{"DeleteResourcePolicy", "PutResourcePolicy"},
		},
		{
			Type:     "aws_codebuild_source_credential",
			Identity: Fields{"arn": {{"response.arn", ""}}},
			Calls:    []string{"ImportSourceCredentials"},
		},
		{
			Type:     "aws_codebuild_source_credential",
			Identity: Fields{"arn": {{"request.arn", ""}}},
			Calls:    []string{"DeleteSourceCredentials"},
		},
	},
	Identities: map[string]Fields{
		"aws_codebuild_project": {"arn": {{"arn", CodeBuildProjectOfARN}}},
	},

	NotMapped: map[string][]string{
		"aws_codebuild_webhook has no identity": {"CreateWebhook", "DeleteWebhook", "UpdateWebhook"},
	},
	Ignored: map[string][]string{
		"it runs, retries, stops or deletes builds, sandboxes or their commands, and configures nothing": {
			"BatchDeleteBuilds", "DeleteBuildBatch", "RetryBuild", "RetryBuildBatch", "StartBuild", "StartBuildBatch",
			"StartCommandExecution", "StartSandbox", "StartSandboxConnection", "StopBuild", "StopBuildBatch", "StopSandbox",
		},
		"it writes the reports of builds, which no configuration holds": {
			"BatchPutCodeCoverages", "BatchPutTestCases", "CreateReport", "DeleteReport", "UpdateReport",
		},
		"it clears a project's cache, and configures nothing": {"InvalidateProjectCache"},
		"it is a permission and not a call":                   {"DeleteOAuthToken", "PersistOAuthToken"},
	},
}
