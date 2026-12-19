package service

import "testing"

func TestECRModel(t *testing.T) {
	testModelled(t, ecr, []modelled{
		{"CreateRepository", `{"repositoryName":"team/app"}`, "", "ecr_repository name=team/app"},
		{"PutImageTagMutability", `{"repositoryName":"app","imageTagMutability":"IMMUTABLE"}`, "", "ecr_repository name=app"},
		{"DeleteRepository", `{"repositoryName":"app","force":true}`, "", lines(
			"ecr_lifecycle_policy repository=app", "ecr_repository name=app", "ecr_repository_policy repository=app",
		)},
		{"TagResource", `{"resourceArn":"arn:aws:ecr:us-west-2:111122223333:repository/team/app"}`, "", "ecr_repository name=team/app"},
		{"UntagResource", `{"resourceArn":"arn:aws:ecr:us-west-2:111122223333:repository-creation-template/team"}`, "", ""},
		{"PutLifecyclePolicy", `{"repositoryName":"app"}`, "", "ecr_lifecycle_policy repository=app"},
		{"SetRepositoryPolicy", `{"repositoryName":"app"}`, "", "ecr_repository_policy repository=app"},
		{"PutImage", `{"repositoryName":"app","imageTag":"v1"}`, "", "ignored"},
	})
}
