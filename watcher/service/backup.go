package service

// AWS Backup names a plan by its ID, a selection by its plan's ID and its own,
// and a vault by its name; the tag calls take the ARN of a plan,
// backup-plan:id, or of a vault, backup-vault:name. A plan with selections
// cannot be deleted. Recovery points, jobs and legal holds are backups and
// their work, which no configuration holds.
var backup = Service{
	Source: "backup.amazonaws.com",

	Rules: []Rule{
		{
			Type:     "aws_backup_plan",
			Identity: Fields{"id": {{"response.backupPlanId", ""}}},
			Calls:    []string{"CreateBackupPlan"},
			Seen:     []string{"CreateBackupPlan"},
		},
		{
			Type:     "aws_backup_plan",
			Identity: Fields{"id": {{"request.backupPlanId", ""}}},
			Calls:    []string{"DeleteBackupPlan", "UpdateBackupPlan"},
			Seen:     []string{"DeleteBackupPlan", "UpdateBackupPlan"},
		},
		{
			Type:     "aws_backup_plan",
			Identity: Fields{"id": {{"request.resourceArn", BackupPlanOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"UntagResource"},
		},
		{
			Type:     "aws_backup_region_settings",
			Identity: Fields{},
			Calls:    []string{"UpdateRegionSettings"},
		},
		{
			Type: "aws_backup_selection",
			Identity: Fields{
				"id":      {{"response.selectionId", ""}},
				"plan_id": {{"request.backupPlanId", ""}},
			},
			Calls: []string{"CreateBackupSelection"},
			Seen:  []string{"CreateBackupSelection"},
		},
		{
			Type: "aws_backup_selection",
			Identity: Fields{
				"id":      {{"request.selectionId", ""}},
				"plan_id": {{"request.backupPlanId", ""}},
			},
			Calls: []string{"DeleteBackupSelection"},
			Seen:  []string{"DeleteBackupSelection"},
		},
		{
			Type:     "aws_backup_vault",
			Identity: Fields{"name": {{"request.backupVaultName", ""}}},
			Calls:    []string{"CreateBackupVault", "DeleteBackupVault"},
			Seen:     []string{"CreateBackupVault", "DeleteBackupVault"},
		},
		{
			Type:     "aws_backup_vault",
			Identity: Fields{"name": {{"request.resourceArn", BackupVaultOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"TagResource"},
		},
	},
	Unnamed: map[string][]Form{
		"TagResource":   backupTagged,
		"UntagResource": backupTagged,
	},

	NotMapped: map[string][]string{
		"aws_backup_framework has no identity":                  {"CreateFramework", "DeleteFramework", "UpdateFramework"},
		"aws_backup_global_settings has no identity":            {"UpdateGlobalSettings"},
		"aws_backup_logically_air_gapped_vault has no identity": {"CreateLogicallyAirGappedBackupVault"},
		"aws_backup_report_plan has no identity":                {"CreateReportPlan", "DeleteReportPlan", "UpdateReportPlan"},
		"aws_backup_restore_testing_plan has no identity":       {"CreateRestoreTestingPlan", "DeleteRestoreTestingPlan", "UpdateRestoreTestingPlan"},
		"aws_backup_restore_testing_selection has no identity": {
			"CreateRestoreTestingSelection", "DeleteRestoreTestingSelection", "UpdateRestoreTestingSelection",
		},
		"aws_backup_vault_lock_configuration has no identity": {"DeleteBackupVaultLockConfiguration", "PutBackupVaultLockConfiguration"},
		"aws_backup_vault_notifications has no identity":      {"DeleteBackupVaultNotifications", "PutBackupVaultNotifications"},
		"aws_backup_vault_policy has no identity":             {"DeleteBackupVaultAccessPolicy", "PutBackupVaultAccessPolicy"},
		"no resource type manages a local or restore access vault, a tiering configuration, a backup access point or a vault's approval team": {
			"AssociateBackupVaultMpaApprovalTeam", "CreateBackupAccessPoint", "CreateLocalBackupVault",
			"CreateRestoreAccessBackupVault", "CreateTieringConfiguration", "DeleteBackupAccessPoint", "DeleteTieringConfiguration",
			"DisassociateBackupVaultMpaApprovalTeam", "RevokeRestoreAccessBackupVault", "UpdateTieringConfiguration",
		},
	},
	Ignored: map[string][]string{
		"it runs or stops a job, or writes recovery points, their indexes or legal holds, which no configuration holds": {
			"CancelLegalHold", "CreateLegalHold", "DeleteRecoveryPoint", "DisassociateRecoveryPoint",
			"DisassociateRecoveryPointFromParent", "PutRestoreValidationResult", "StartBackupJob", "StartCopyJob",
			"StartReportJob", "StartRestoreJob", "StartScanJob", "StopBackupJob", "UpdateRecoveryPointIndexSettings",
			"UpdateRecoveryPointLifecycle",
		},
		"it is a permission and not a call": {
			"CopyFromBackupVault", "CopyIntoBackupVault", "DeleteBackupVaultSharingPolicy", "ListIndexedRecoveryPointsForSearch",
			"PutBackupVaultSharingPolicy", "SearchRecoveryPoint",
		},
	},
}

// backupTagged are the objects that the tag calls take and that have no
// identity, or that no resource type manages.
var backupTagged = append(
	kinds("request.resourceArn", "frameworks, report plans, restore testing plans and legal holds have no identity",
		"framework:*", "report-plan:*", "restore-testing-plan:*", "legal-hold:*"),
	kinds("request.resourceArn", "no resource type manages a recovery point, a tiering configuration or a backup access point",
		"recovery-point:*", "tiering-configuration:*", "accesspoint/")...)
