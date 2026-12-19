package service

import "testing"

func TestKMSEvents(t *testing.T) {
	testEvents(t, kms, map[string]string{"CreateGrant": "not_mapped", "RetireGrant": "not_mapped"})
}

func TestKMSModel(t *testing.T) {
	testModelled(t, kms, []modelled{
		{"CreateKey", `{"description":"d"}`, `{"keyMetadata":{"keyId":"k-1","arn":"arn:aws:kms:us-west-2:111122223333:key/k-1"}}`, "kms_key id=k-1"},
		{"EnableKeyRotation", `{"keyId":"k-1"}`, "", "kms_key id=k-1"},
		{"PutKeyPolicy", `{"keyId":"arn:aws:kms:us-west-2:111122223333:key/mrk-1","policyName":"default"}`, "", "kms_key id=mrk-1"},
		{"ScheduleKeyDeletion", `{"keyId":"k-1","pendingWindowInDays":7}`, "", "kms_key id=k-1"},
		{"UntagResource", `{"keyId":"k-1","tagKeys":["a"]}`, "", "kms_key id=k-1"},
		{"UpdateAlias", `{"aliasName":"alias/app","targetKeyId":"k-2"}`, "", "kms_alias name=alias/app"},
		{"GenerateDataKey", `{"keyId":"k-1"}`, "", "ignored"},
	})
}

// KMS deletes a key by itself when its waiting period ends.
func TestKMSDeletesKey(t *testing.T) {
	got := objects(t, `{"eventID":"e","eventTime":"2026-11-20T07:07:17Z","eventType":"AwsServiceEvent","eventSource":"kms.amazonaws.com",
		"eventName":"DeleteKey","requestParameters":null,"responseElements":null,
		"resources":[{"accountId":"111122223333","type":"AWS::KMS::Key","ARN":"arn:aws:kms:us-west-2:111122223333:key/k-1"}]}`)
	if want := "kms_key id=k-1"; got != want {
		t.Errorf("wrote %q, want %q", got, want)
	}
}
