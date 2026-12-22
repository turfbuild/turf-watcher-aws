package service

import "testing"

// The calls of a capture that created, changed and destroyed one object of
// each kind, with the Terraform provider and by hand.
func TestBackupEvents(t *testing.T) {
	testEvents(t, backup, map[string]string{
		"CreateBackupPlan":             "backup_plan id=11111111-2222-4333-8444-000000000131",
		"CreateBackupSelection":        "backup_selection id=11111111-2222-4333-8444-000000000127 plan_id=11111111-2222-4333-8444-000000000131",
		"CreateBackupSelection failed": "unnamed",
		"CreateBackupVault":            "backup_vault name=example-vault",
		"DeleteBackupPlan":             "backup_plan id=11111111-2222-4333-8444-000000000131",
		"DeleteBackupSelection":        "backup_selection id=11111111-2222-4333-8444-000000000127 plan_id=11111111-2222-4333-8444-000000000131",
		"DeleteBackupVault":            "backup_vault name=example-vault",
		"TagResource":                  "backup_vault name=example-vault",
		"UntagResource":                "backup_plan id=11111111-2222-4333-8444-000000000131",
		"UpdateBackupPlan":             "backup_plan id=11111111-2222-4333-8444-000000000131",
	})
}

func TestBackupModel(t *testing.T) {
	const (
		arn  = "arn:aws:backup:us-west-2:111122223333:"
		plan = "8f81f553-3a74-4a3f-b93d-b3360dc80c50"
	)
	testModelled(t, backup, []modelled{
		{"CreateBackupPlan", `{"backupPlan":{"backupPlanName":"daily"}}`, `{"backupPlanId":"` + plan + `","backupPlanArn":"` + arn + `backup-plan:` + plan + `"}`,
			"backup_plan id=" + plan},
		{"UpdateBackupPlan", `{"backupPlanId":"` + plan + `","backupPlan":{"backupPlanName":"daily"}}`, "", "backup_plan id=" + plan},
		{"DeleteBackupPlan", `{"backupPlanId":"` + plan + `"}`, "", "backup_plan id=" + plan},
		{"TagResource", `{"resourceArn":"` + arn + `backup-plan:` + plan + `","tags":{"a":"b"}}`, "", "backup_plan id=" + plan},
		{"UntagResource", `{"resourceArn":"` + arn + `backup-vault:main","tagKeyList":["a"]}`, "", "backup_vault name=main"},
		{"TagResource", `{"resourceArn":"` + arn + `framework:checks-1"}`, "", "unnamed"},
		// A selection is named by its plan and its own ID.
		{"CreateBackupSelection", `{"backupPlanId":"` + plan + `","backupSelection":{"selectionName":"all"}}`,
			`{"selectionId":"s-1","backupPlanId":"` + plan + `"}`, "backup_selection id=s-1 plan_id=" + plan},
		{"DeleteBackupSelection", `{"backupPlanId":"` + plan + `","selectionId":"s-1"}`, "", "backup_selection id=s-1 plan_id=" + plan},
		{"CreateBackupVault", `{"backupVaultName":"main"}`, `{"backupVaultName":"main"}`, "backup_vault name=main"},
		{"DeleteBackupVault", `{"backupVaultName":"main"}`, "", "backup_vault name=main"},
		{"UpdateRegionSettings", `{"resourceTypeOptInPreference":{"EFS":true}}`, "", "backup_region_settings"},
		{"PutBackupVaultAccessPolicy", `{"backupVaultName":"main","policy":"{}"}`, "", "not_mapped"},
		{"DeleteRecoveryPoint", `{"backupVaultName":"main","recoveryPointArn":"arn:aws:ec2:us-west-2::snapshot/snap-1"}`, "", "ignored"},
		{"StartBackupJob", `{"backupVaultName":"main"}`, "", "ignored"},
	})
}
