package service

// ECR names a repository by its name, and by its ARN in the tag calls. A
// repository's lifecycle policy and its policy have the repository's name as
// their identity, and go with it.
var ecr = Service{
	Source: "ecr.amazonaws.com",

	Rules: []Rule{
		{
			Type:     "aws_ecr_repository",
			Identity: Fields{"name": {{"request.repositoryName", ""}}},
			Calls: []string{
				"CreateRepository", "DeleteRepository", "PutImageScanningConfiguration", "PutImageTagMutability",
			},
			Seen: []string{"CreateRepository", "DeleteRepository", "PutImageScanningConfiguration", "PutImageTagMutability"},
		},
		{
			Type:     "aws_ecr_repository",
			Identity: Fields{"name": {{"request.resourceArn", RepositoryOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_ecr_lifecycle_policy",
			Identity: Fields{"repository": {{"request.repositoryName", ""}}},
			Calls:    []string{"DeleteLifecyclePolicy", "DeleteRepository", "PutLifecyclePolicy"},
			Seen:     []string{"DeleteLifecyclePolicy", "DeleteRepository", "PutLifecyclePolicy"},
		},
		{
			Type:     "aws_ecr_repository_policy",
			Identity: Fields{"repository": {{"request.repositoryName", ""}}},
			Calls:    []string{"DeleteRepository", "DeleteRepositoryPolicy", "SetRepositoryPolicy"},
			Seen:     []string{"DeleteRepository", "DeleteRepositoryPolicy", "SetRepositoryPolicy"},
		},
	},

	Unnamed: map[string]string{
		"TagResource":   "it tags repository creation templates too, which have no identity",
		"UntagResource": "it tags repository creation templates too, which have no identity",
	},

	NotMapped: map[string][]string{
		"aws_ecr_account_setting has no identity":                 {"PutAccountSetting"},
		"aws_ecr_pull_through_cache_rule has no identity":         {"CreatePullThroughCacheRule", "DeletePullThroughCacheRule", "UpdatePullThroughCacheRule"},
		"aws_ecr_pull_time_update_exclusion has no identity":      {"DeregisterPullTimeUpdateExclusion", "RegisterPullTimeUpdateExclusion"},
		"aws_ecr_registry_policy has no identity":                 {"DeleteRegistryPolicy", "PutRegistryPolicy"},
		"aws_ecr_registry_scanning_configuration has no identity": {"PutRegistryScanningConfiguration"},
		"aws_ecr_replication_configuration has no identity":       {"PutReplicationConfiguration"},
		"aws_ecr_repository_creation_template has no identity": {
			"CreateRepositoryCreationTemplate", "DeleteRepositoryCreationTemplate", "UpdateRepositoryCreationTemplate",
		},
		"no resource type manages a registry's signing": {"DeleteSigningConfiguration", "PutSigningConfiguration"},
	},
	Ignored: map[string][]string{
		"it pushes, pulls, copies or deletes images, which no resource type with an identity manages": {
			"BatchDeleteImage", "BatchGetImage", "CompleteLayerUpload", "GetDownloadUrlForLayer", "InitiateLayerUpload",
			"PutImage", "ReplicateImage", "ReplicateImageDelete", "StartReplicationBackfill", "StopReplicationBackfill",
			"UpdateImageStorageClass", "UploadLayerPart",
		},
		"it scans, previews or lists and configures nothing": {"ListImageReferrers", "StartImageScan", "StartLifecyclePolicyPreview"},
	},
}
