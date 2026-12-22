package service

// EFS names a file system, an access point and a mount target by their IDs:
// fs-, fsap- and fsmt-. A file system's policy, its backup policy and its
// replication configuration are named by the file system's ID too, and go
// when it does: a file system that has mount targets or a replication
// configuration cannot be deleted. A call takes a file system or an access
// point by its ID or its ARN. Replicating to a file system that is there
// changes its replication overwrite protection, in its own region; deleting
// the replication changes it back, by a call that names only the source.
var elasticfilesystem = Service{
	Source: "elasticfilesystem.amazonaws.com",

	Rules: []Rule{
		{
			Type:     "aws_efs_access_point",
			Identity: Fields{"id": {{"response.accessPointId", ""}}},
			Calls:    []string{"CreateAccessPoint"},
			Seen:     []string{"CreateAccessPoint"},
		},
		{
			Type:     "aws_efs_access_point",
			Identity: Fields{"id": {{"request.accessPointId", EFSAccessPoint}}},
			Calls:    []string{"DeleteAccessPoint"},
			Seen:     []string{"DeleteAccessPoint"},
		},
		{
			Type:     "aws_efs_access_point",
			Identity: Fields{"id": {{"request.resourceId", EFSAccessPoint}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"TagResource"},
		},
		{
			Type:     "aws_efs_backup_policy",
			Identity: Fields{"id": {{"request.fileSystemId", EFSFileSystem}}},
			Calls:    []string{"DeleteFileSystem", "PutBackupPolicy"},
			Seen:     []string{"DeleteFileSystem", "PutBackupPolicy"},
		},
		{
			Type:     "aws_efs_file_system",
			Identity: Fields{"id": {{"response.fileSystemId", ""}}},
			Calls:    []string{"CreateFileSystem"},
			Seen:     []string{"CreateFileSystem"},
		},
		{
			Type:     "aws_efs_file_system",
			Identity: Fields{"id": {{"request.fileSystemId", EFSFileSystem}}},
			Calls: []string{
				"CreateTags", "DeleteFileSystem", "DeleteTags", "PutLifecycleConfiguration", "UpdateFileSystem",
				"UpdateFileSystemProtection",
			},
			Seen: []string{"CreateTags", "DeleteFileSystem", "DeleteTags", "PutLifecycleConfiguration", "UpdateFileSystem", "UpdateFileSystemProtection"},
		},
		{
			Type:     "aws_efs_file_system",
			Identity: Fields{"id": {{"request.resourceId", EFSFileSystem}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"UntagResource"},
		},
		{
			// The destination, in the region that the call names.
			Type: "aws_efs_file_system",
			Identity: Fields{"id": {
				{"response.destinations[].fileSystemId", EFSFileSystem}, {"request.destinations[].fileSystemId", EFSFileSystem},
			}},
			Region: []From{
				{"response.destinations[].region", ""}, {"request.destinations[].region", ""},
				{"request.destinations[].fileSystemId", ARNRegion},
			},
			Calls: []string{"CreateReplicationConfiguration"},
		},
		{
			Type:     "aws_efs_file_system_policy",
			Identity: Fields{"id": {{"request.fileSystemId", EFSFileSystem}}},
			Calls:    []string{"DeleteFileSystem", "DeleteFileSystemPolicy", "PutFileSystemPolicy"},
			Seen:     []string{"DeleteFileSystem", "DeleteFileSystemPolicy", "PutFileSystemPolicy"},
		},
		{
			Type:     "aws_efs_mount_target",
			Identity: Fields{"id": {{"response.mountTargetId", ""}}},
			Calls:    []string{"CreateMountTarget"},
		},
		{
			Type:     "aws_efs_mount_target",
			Identity: Fields{"id": {{"request.mountTargetId", ""}}},
			Calls:    []string{"DeleteMountTarget", "ModifyMountTargetSecurityGroups"},
		},
		{
			Type:     "aws_efs_replication_configuration",
			Identity: Fields{"id": {{"request.sourceFileSystemId", EFSFileSystem}}},
			Calls:    []string{"CreateReplicationConfiguration", "DeleteReplicationConfiguration"},
		},
	},

	NotMapped: map[string][]string{
		"no resource type manages the account's preference for long IDs": {"PutAccountPreferences"},
	},
	Ignored: map[string][]string{
		"it is a permission and not a call": {"Backup", "ClientRootAccess", "ClientWrite", "ReplicationWrite", "Restore"},
	},
}
