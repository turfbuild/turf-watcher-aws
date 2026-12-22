package service

import "testing"

// The calls of a capture that created, changed and destroyed one object of
// each kind, with the Terraform provider and by hand.
func TestEFSEvents(t *testing.T) {
	testEvents(t, elasticfilesystem, map[string]string{
		"CreateAccessPoint": "efs_access_point id=fsap-0aaaaaaaaaaaaaaa2",
		"CreateFileSystem":  "efs_file_system id=fs-0aaaaaaaaaaaaaaa1",
		"CreateTags":        "efs_file_system id=fs-0aaaaaaaaaaaaaaa1",
		"DeleteAccessPoint": "efs_access_point id=fsap-0aaaaaaaaaaaaaaa2",
		"DeleteFileSystem": lines(
			"efs_backup_policy id=fs-0aaaaaaaaaaaaaaa1",
			"efs_file_system id=fs-0aaaaaaaaaaaaaaa1",
			"efs_file_system_policy id=fs-0aaaaaaaaaaaaaaa1",
		),
		"DeleteFileSystemPolicy":     "efs_file_system_policy id=fs-0aaaaaaaaaaaaaaa1",
		"DeleteTags":                 "efs_file_system id=fs-0aaaaaaaaaaaaaaa1",
		"PutBackupPolicy":            "efs_backup_policy id=fs-0aaaaaaaaaaaaaaa1",
		"PutFileSystemPolicy":        "efs_file_system_policy id=fs-0aaaaaaaaaaaaaaa1",
		"PutLifecycleConfiguration":  "efs_file_system id=fs-0aaaaaaaaaaaaaaa1",
		"TagResource":                "efs_access_point id=fsap-0aaaaaaaaaaaaaaa2",
		"UntagResource":              "efs_file_system id=fs-0aaaaaaaaaaaaaaa1",
		"UpdateFileSystem":           "efs_file_system id=fs-0aaaaaaaaaaaaaaa1",
		"UpdateFileSystemProtection": "efs_file_system id=fs-0aaaaaaaaaaaaaaa1",
	})
}

func TestEFSModel(t *testing.T) {
	const arn = "arn:aws:elasticfilesystem:us-west-2:111122223333:"
	testModelled(t, elasticfilesystem, []modelled{
		{"CreateFileSystem", `{"creationToken":"t-1","encrypted":true}`, `{"fileSystemId":"fs-0123","lifeCycleState":"creating"}`, "efs_file_system id=fs-0123"},
		{"UpdateFileSystem", `{"fileSystemId":"fs-0123","throughputMode":"elastic"}`, "", "efs_file_system id=fs-0123"},
		{"PutLifecycleConfiguration", `{"fileSystemId":"fs-0123","lifecyclePolicies":[]}`, "", "efs_file_system id=fs-0123"},
		{"UpdateFileSystemProtection", `{"fileSystemId":"fs-0123","replicationOverwriteProtection":"DISABLED"}`, "", "efs_file_system id=fs-0123"},
		{"CreateTags", `{"fileSystemId":"fs-0123","tags":[{"key":"a","value":"b"}]}`, "", "efs_file_system id=fs-0123"},
		// A file system's policies go with it.
		{"DeleteFileSystem", `{"fileSystemId":"fs-0123"}`, "", lines(
			"efs_backup_policy id=fs-0123", "efs_file_system id=fs-0123", "efs_file_system_policy id=fs-0123",
		)},
		// A call takes a file system or an access point by its ID or its ARN.
		{"DeleteFileSystem", `{"fileSystemId":"` + arn + `file-system/fs-0123"}`, "", lines(
			"efs_backup_policy id=fs-0123", "efs_file_system id=fs-0123", "efs_file_system_policy id=fs-0123",
		)},
		{"PutFileSystemPolicy", `{"fileSystemId":"` + arn + `file-system/fs-0123","policy":"{}"}`, "", "efs_file_system_policy id=fs-0123"},
		{"DeleteAccessPoint", `{"accessPointId":"` + arn + `access-point/fsap-0456"}`, "", "efs_access_point id=fsap-0456"},
		{"DeleteReplicationConfiguration", `{"sourceFileSystemId":"` + arn + `file-system/fs-0123"}`, "", "efs_replication_configuration id=fs-0123"},
		{"UpdateFileSystem", `{"fileSystemId":"` + arn + `access-point/fsap-0456"}`, "", "unnamed"},
		{"TagResource", `{"resourceId":"fs-0123","tags":[]}`, "", "efs_file_system id=fs-0123"},
		{"TagResource", `{"resourceId":"` + arn + `file-system/fs-0123","tags":[]}`, "", "efs_file_system id=fs-0123"},
		{"UntagResource", `{"resourceId":"fsap-0456","tagKeys":["a"]}`, "", "efs_access_point id=fsap-0456"},
		{"UntagResource", `{"resourceId":"` + arn + `access-point/fsap-0456","tagKeys":["a"]}`, "", "efs_access_point id=fsap-0456"},
		{"TagResource", `{"resourceId":"fsmt-0789"}`, "", "unnamed"},
		{"PutFileSystemPolicy", `{"fileSystemId":"fs-0123","policy":"{}"}`, `{"fileSystemId":"fs-0123"}`, "efs_file_system_policy id=fs-0123"},
		{"DeleteFileSystemPolicy", `{"fileSystemId":"fs-0123"}`, "", "efs_file_system_policy id=fs-0123"},
		{"PutBackupPolicy", `{"fileSystemId":"fs-0123","backupPolicy":{"status":"ENABLED"}}`, "", "efs_backup_policy id=fs-0123"},
		{"CreateAccessPoint", `{"fileSystemId":"fs-0123"}`, `{"accessPointId":"fsap-0456","fileSystemId":"fs-0123"}`, "efs_access_point id=fsap-0456"},
		{"DeleteAccessPoint", `{"accessPointId":"fsap-0456"}`, "", "efs_access_point id=fsap-0456"},
		{"CreateMountTarget", `{"fileSystemId":"fs-0123","subnetId":"subnet-1"}`, `{"mountTargetId":"fsmt-0789","fileSystemId":"fs-0123"}`, "efs_mount_target id=fsmt-0789"},
		{"ModifyMountTargetSecurityGroups", `{"mountTargetId":"fsmt-0789","securityGroups":["sg-1"]}`, "", "efs_mount_target id=fsmt-0789"},
		{"DeleteMountTarget", `{"mountTargetId":"fsmt-0789"}`, "", "efs_mount_target id=fsmt-0789"},
		// Replicating to a new file system names none that is there.
		{"CreateReplicationConfiguration", `{"sourceFileSystemId":"fs-0123","destinations":[{"region":"us-east-1"}]}`, "", "efs_replication_configuration id=fs-0123"},
		// Replicating to one that is there changes its protection.
		{"CreateReplicationConfiguration", `{"sourceFileSystemId":"fs-0123","destinations":[{"region":"us-east-1","fileSystemId":"fs-0999"}]}`,
			`{"sourceFileSystemId":"fs-0123","destinations":[{"status":"ENABLING","fileSystemId":"fs-0999","region":"us-east-1"}]}`, lines(
				"efs_file_system id=fs-0999 in us-east-1", "efs_replication_configuration id=fs-0123",
			)},
		{"CreateReplicationConfiguration", `{"sourceFileSystemId":"fs-0123","destinations":[{"fileSystemId":"arn:aws:elasticfilesystem:eu-west-1:111122223333:file-system/fs-0999"}]}`, "", lines(
			"efs_file_system id=fs-0999 in eu-west-1", "efs_replication_configuration id=fs-0123",
		)},
		{"CreateReplicationConfiguration", `{"sourceFileSystemId":"fs-0123","destinations":[{"fileSystemId":"fs-0999"}]}`, "", lines(
			"efs_file_system id=fs-0999", "efs_replication_configuration id=fs-0123",
		)},
		{"DeleteReplicationConfiguration", `{"sourceFileSystemId":"fs-0123"}`, "", "efs_replication_configuration id=fs-0123"},
		{"PutAccountPreferences", `{"resourceIdType":"LONG_ID"}`, "", "not_mapped"},
	})
}
