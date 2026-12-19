package service

import "testing"

// The calls of a capture that created, changed and destroyed one object of
// each kind, with the Terraform provider and by hand.
func TestECREvents(t *testing.T) {
	testEvents(t, ecr, map[string]string{
		"CreateRepository":      "ecr_repository name=example-repo",
		"DeleteLifecyclePolicy": "ecr_lifecycle_policy repository=example-repo",
		"DeleteRepository": lines(
			"ecr_lifecycle_policy repository=example-repo",
			"ecr_repository name=example-repo",
			"ecr_repository_policy repository=example-repo",
		),
		"DeleteRepositoryPolicy":        "ecr_repository_policy repository=example-repo",
		"PutImageScanningConfiguration": "ecr_repository name=example-repo",
		"PutImageTagMutability":         "ecr_repository name=example-repo",
		"PutLifecyclePolicy":            "ecr_lifecycle_policy repository=example-repo",
		"SetRepositoryPolicy":           "ecr_repository_policy repository=example-repo",
		"TagResource":                   "ecr_repository name=example-repo",
		"UntagResource":                 "ecr_repository name=example-repo",
	})
}

func TestECRModel(t *testing.T) {
	testModelled(t, ecr, []modelled{
		{"CreateRepository", `{"repositoryName":"team/app"}`, "", "ecr_repository name=team/app"},
		{"PutImageTagMutability", `{"repositoryName":"app","imageTagMutability":"IMMUTABLE"}`, "", "ecr_repository name=app"},
		{"DeleteRepository", `{"repositoryName":"app","force":true}`, "", lines(
			"ecr_lifecycle_policy repository=app", "ecr_repository name=app", "ecr_repository_policy repository=app",
		)},
		{"TagResource", `{"resourceArn":"arn:aws:ecr:us-west-2:111122223333:repository/team/app"}`, "", "ecr_repository name=team/app"},
		{"UntagResource", `{"resourceArn":"arn:aws:ecr:us-west-2:111122223333:repository-creation-template/team"}`, "", "unnamed"},
		{"PutLifecyclePolicy", `{"repositoryName":"app"}`, "", "ecr_lifecycle_policy repository=app"},
		{"SetRepositoryPolicy", `{"repositoryName":"app"}`, "", "ecr_repository_policy repository=app"},
		{"PutImage", `{"repositoryName":"app","imageTag":"v1"}`, "", "ignored"},
	})
}
