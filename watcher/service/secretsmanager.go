package service

// Secrets Manager names a secret by its name, its ARN, or a partial ARN
// without the random suffix that AWS adds to every secret's ARN. The rules
// compare secrets by name: SecretName reads it from each form, in the event
// and in the identity.
var secretsmanager = Service{
	Source: "secretsmanager.amazonaws.com",
	// A version that has lost its last staging label is deleted by the
	// service, and these events do not name the version: see NotMapped.
	Internal: []string{"EndSecretVersionDelete", "StartSecretVersionDelete"},

	Rules: []Rule{
		{
			Type:     "aws_secretsmanager_secret",
			Identity: Fields{"arn": {{"request.name", SecretName}}},
			Calls:    []string{"CreateSecret"},
			Seen:     []string{"CreateSecret"},
		},
		{
			Type:     "aws_secretsmanager_secret",
			Identity: Fields{"arn": {{"request.secretId", SecretName}}},
			Calls: []string{
				"AssociateCrossAccountReplica", "DeleteResourcePolicy", "DeleteSecret", "DisassociateCrossAccountReplica",
				"PutResourcePolicy", "RemoveRegionsFromReplication", "ReplicateSecretToRegions", "RestoreSecret",
				"StopReplicationToReplica", "TagResource", "UntagResource", "UpdateSecret",
			},
			Seen: []string{"DeleteResourcePolicy", "DeleteSecret", "PutResourcePolicy", "TagResource", "UntagResource", "UpdateSecret"},
		},
		{
			Type:     "aws_secretsmanager_secret_policy",
			Identity: Fields{"secret_arn": {{"request.secretId", SecretName}}},
			Calls:    []string{"DeleteResourcePolicy", "DeleteSecret", "PutResourcePolicy", "RestoreSecret"},
			Seen:     []string{"DeleteResourcePolicy", "DeleteSecret", "PutResourcePolicy"},
		},
		{
			Type:     "aws_secretsmanager_secret_rotation",
			Identity: Fields{"secret_id": {{"request.secretId", SecretName}}},
			Calls:    []string{"CancelRotateSecret", "DeleteSecret", "RestoreSecret", "RotateSecret"},
			Seen:     []string{"DeleteSecret"},
		},
		{
			// A version that the call does not name is a new one, and its ID is
			// in the response.
			Type: "aws_secretsmanager_secret_version",
			Identity: Fields{
				"secret_id":  {{"request.secretId", SecretName}},
				"version_id": {{"request.clientRequestToken", ""}, {"response.versionId", ""}},
			},
			Calls: []string{"PutSecretValue"},
			Seen:  []string{"PutSecretValue"},
		},
		{
			// Moving a label changes the version that it leaves and the one that
			// it goes to.
			Type: "aws_secretsmanager_secret_version",
			Identity: Fields{
				"secret_id":  {{"request.secretId", SecretName}},
				"version_id": {{"request.moveToVersionId", ""}},
			},
			Calls: []string{"UpdateSecretVersionStage"},
		},
		{
			Type: "aws_secretsmanager_secret_version",
			Identity: Fields{
				"secret_id":  {{"request.secretId", SecretName}},
				"version_id": {{"request.removeFromVersionId", ""}},
			},
			Calls: []string{"UpdateSecretVersionStage"},
			Seen:  []string{"UpdateSecretVersionStage"},
		},
		{
			// A new current version takes AWSCURRENT from the one before, and a
			// deleted secret takes its versions along.
			Type:     "aws_secretsmanager_secret_version",
			Identity: Fields{"secret_id": {{"request.secretId", SecretName}}},
			GoesWith: []string{"DeleteSecret", "PutSecretValue", "RestoreSecret", "UpdateSecret"},
			Seen:     []string{"DeleteSecret", "PutSecretValue", "UpdateSecret"},
		},
	},
	Identities: map[string]Fields{
		"aws_secretsmanager_secret":          {"arn": {{"arn", SecretName}}},
		"aws_secretsmanager_secret_policy":   {"secret_arn": {{"secret_arn", SecretName}}},
		"aws_secretsmanager_secret_rotation": {"secret_id": {{"secret_id", SecretName}}},
		"aws_secretsmanager_secret_version": {
			"secret_id":  {{"secret_id", SecretName}},
			"version_id": {{"version_id", ""}},
		},
	},

	NotMapped: map[string][]string{
		"the service deletes a version that no staging label is on, an aws_secretsmanager_secret_version, and the event names its secret and not the version": {
			"EndSecretVersionDelete", "StartSecretVersionDelete",
		},
		"no resource type manages it": {"AcceptCrossAccountReplication"},
	},
	Ignored: map[string][]string{
		"it checks a policy and changes nothing": {"ValidateResourcePolicy"},
	},
}
