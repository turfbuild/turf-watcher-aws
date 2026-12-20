package service

import "testing"

func TestCodeBuildModel(t *testing.T) {
	const (
		arn     = "arn:aws:codebuild:us-west-2:111122223333:"
		project = arn + "project/build"
		reports = arn + "report-group/build-tests"
		fleet   = arn + "fleet/linux:0b1c2d3e-4f50-6172-8394-a5b6c7d8e9f0"
		token   = arn + "token/github"
	)
	testModelled(t, codebuild, []modelled{
		{"CreateProject", `{"name":"build","serviceRole":"arn:aws:iam::111122223333:role/cb"}`, `{"project":{"name":"build","arn":"` + project + `"}}`,
			"codebuild_project arn=build"},
		{"UpdateProject", `{"name":"build","timeoutInMinutes":30}`, "", "codebuild_project arn=build"},
		{"DeleteProject", `{"name":"build"}`, "", "codebuild_project arn=build"},
		// As CloudTrail records them, with the project's ARN for its name.
		{"UpdateProject", `{"name":"` + project + `","description":"d"}`, "", "codebuild_project arn=build"},
		{"DeleteProject", `{"name":"` + project + `"}`, "", "codebuild_project arn=build"},
		{"DeleteProject", `{"name":"` + arn + `report-group/build"}`, "", "unnamed"},
		{"UpdateProjectVisibility", `{"projectArn":"` + project + `","projectVisibility":"PRIVATE"}`, "", "codebuild_project arn=build"},
		{"CreateFleet", `{"name":"linux","baseCapacity":1}`, `{"fleet":{"arn":"` + fleet + `","name":"linux"}}`, "codebuild_fleet arn=" + fleet},
		{"UpdateFleet", `{"arn":"` + fleet + `","baseCapacity":2}`, "", "codebuild_fleet arn=" + fleet},
		{"DeleteFleet", `{"arn":"` + fleet + `"}`, "", "codebuild_fleet arn=" + fleet},
		{"CreateReportGroup", `{"name":"build-tests","type":"TEST"}`, `{"reportGroup":{"arn":"` + reports + `"}}`, "codebuild_report_group arn=" + reports},
		{"DeleteReportGroup", `{"arn":"` + reports + `","deleteReports":true}`, "", "codebuild_report_group arn=" + reports},
		{"PutResourcePolicy", `{"resourceArn":"` + project + `","policy":"{}"}`, `{"resourceArn":"` + project + `"}`, "codebuild_resource_policy resource_arn=" + project},
		{"ImportSourceCredentials", `{"serverType":"GITHUB","authType":"PERSONAL_ACCESS_TOKEN"}`, `{"arn":"` + token + `"}`, "codebuild_source_credential arn=" + token},
		{"DeleteSourceCredentials", `{"arn":"` + token + `"}`, `{"arn":"` + token + `"}`, "codebuild_source_credential arn=" + token},
		{"CreateWebhook", `{"projectName":"build"}`, "", "not_mapped"},
		{"StartBuild", `{"projectName":"build"}`, "", "ignored"},
	})
}

func TestCodeBuildIdentity(t *testing.T) {
	if got := Default.Identity("aws_codebuild_project", map[string]any{"arn": "arn:aws:codebuild:us-west-2:111122223333:project/build"}); got["arn"] != "build" {
		t.Errorf("%v", got)
	}
}
