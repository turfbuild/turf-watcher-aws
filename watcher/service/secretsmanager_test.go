package service

import (
	"maps"
	"testing"
)

// The calls of a capture that created, changed and destroyed one object of
// each kind, with the Terraform provider and by hand.
func TestSecretsManagerEvents(t *testing.T) {
	testEvents(t, secretsmanager, map[string]string{
		"CreateSecret": "secretsmanager_secret arn=example-secret",
		"DeleteResourcePolicy": lines(
			"secretsmanager_secret arn=example-secret",
			"secretsmanager_secret_policy secret_arn=example-secret",
		),
		"DeleteSecret": lines(
			"+secretsmanager_secret_version secret_id=example-secret",
			"secretsmanager_secret arn=example-secret",
			"secretsmanager_secret_policy secret_arn=example-secret",
			"secretsmanager_secret_rotation secret_id=example-secret",
		),
		"EndSecretVersionDelete": "not_mapped",
		"PutResourcePolicy": lines(
			"secretsmanager_secret arn=example-secret",
			"secretsmanager_secret_policy secret_arn=example-secret",
		),
		"PutSecretValue": lines(
			"+secretsmanager_secret_version secret_id=example-secret",
			"secretsmanager_secret_version secret_id=example-secret version_id=example-oob-token-000000000000000001",
		),
		"StartSecretVersionDelete": "not_mapped",
		"TagResource":              "secretsmanager_secret arn=example-secret",
		"UntagResource":            "secretsmanager_secret arn=example-secret",
		"UpdateSecret": lines(
			"+secretsmanager_secret_version secret_id=example-secret",
			"secretsmanager_secret arn=example-secret",
		),
		"UpdateSecretVersionStage": "secretsmanager_secret_version secret_id=example-secret version_id=terraform-exampletoken00000000000005",
	})
}

func TestSecretsManagerModel(t *testing.T) {
	const arn = "arn:aws:secretsmanager:us-west-2:111122223333:secret:db/password-AbC123"
	testModelled(t, secretsmanager, []modelled{
		{"CreateSecret", `{"name":"db/password"}`, `{"aRN":"` + arn + `","name":"db/password","versionId":"v-1"}`, "secretsmanager_secret arn=db/password"},
		{"UpdateSecret", `{"secretId":"db/password","description":"d"}`, "", lines(
			"secretsmanager_secret arn=db/password", "+secretsmanager_secret_version secret_id=db/password",
		)},
		// A call takes the name, the ARN, or the ARN without the suffix.
		{"TagResource", `{"secretId":"` + arn + `"}`, "", "secretsmanager_secret arn=db/password"},
		{"UntagResource", `{"secretId":"arn:aws:secretsmanager:us-west-2:111122223333:secret:db/password"}`, "", "secretsmanager_secret arn=db/password"},
		{"TagResource", `{"secretId":"arn:aws:secretsmanager:us-west-2:111122223333:secret:db/pass-word"}`, "", "secretsmanager_secret arn=db/pass-word"},
		// Not a secret's ARN.
		{"TagResource", `{"secretId":"arn:aws:kms:us-west-2:111122223333:key/k-1"}`, "", "unnamed"},
		{"PutResourcePolicy", `{"secretId":"db/password"}`, "", lines(
			"secretsmanager_secret arn=db/password", "secretsmanager_secret_policy secret_arn=db/password",
		)},
		{"RotateSecret", `{"secretId":"` + arn + `"}`, "", "secretsmanager_secret_rotation secret_id=db/password"},
		{"DeleteSecret", `{"secretId":"db/password","recoveryWindowInDays":7}`, "", lines(
			"secretsmanager_secret arn=db/password", "secretsmanager_secret_policy secret_arn=db/password",
			"secretsmanager_secret_rotation secret_id=db/password", "+secretsmanager_secret_version secret_id=db/password",
		)},
		{"PutSecretValue", `{"secretId":"db/password","clientRequestToken":"v-2","secretString":"HIDDEN_DUE_TO_SECURITY_REASONS"}`,
			`{"aRN":"` + arn + `","versionId":"v-2"}`, lines(
				"secretsmanager_secret_version secret_id=db/password version_id=v-2", "+secretsmanager_secret_version secret_id=db/password",
			)},
		{"UpdateSecretVersionStage", `{"secretId":"db/password","versionStage":"AWSCURRENT","moveToVersionId":"v-2","removeFromVersionId":"v-1"}`, "", lines(
			"secretsmanager_secret_version secret_id=db/password version_id=v-1", "secretsmanager_secret_version secret_id=db/password version_id=v-2",
		)},
		{"ValidateResourcePolicy", `{"secretId":"db/password"}`, "", "ignored"},
	})
}

// An identity has the ARN with its suffix, or for a version what the
// configuration says, and compares by name.
func TestSecretsManagerIdentity(t *testing.T) {
	for _, tt := range []struct {
		typ  string
		in   map[string]any
		want map[string]string
	}{
		{"aws_secretsmanager_secret", map[string]any{"arn": "arn:aws:secretsmanager:us-west-2:111122223333:secret:db/password-AbC123"}, map[string]string{"arn": "db/password"}},
		{"aws_secretsmanager_secret_rotation", map[string]any{"secret_id": "arn:aws:secretsmanager:us-west-2:111122223333:secret:a-b-c-x1Y2z3"}, map[string]string{"secret_id": "a-b-c"}},
		{"aws_secretsmanager_secret_version", map[string]any{"secret_id": "db/password", "version_id": "v-1"}, map[string]string{"secret_id": "db/password", "version_id": "v-1"}},
	} {
		if got := Default.Identity(tt.typ, tt.in); !maps.Equal(got, tt.want) {
			t.Errorf("%s %v: %v, want %v", tt.typ, tt.in, got, tt.want)
		}
	}
}
