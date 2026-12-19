package service

// S3's bucket resources share one identity, {bucket}. The provider's
// aws_s3_bucket also reads most of the settings that have a resource of their
// own, so their calls write it too.
//
// CloudTrail's names of these events are in the S3 User Guide, "Amazon S3
// CloudTrail events". Event history has no calls on objects.
var s3 = Service{
	Source: "s3.amazonaws.com",
	Recorded: map[string]string{
		"DeletePublicAccessBlock":            "DeleteBucketPublicAccessBlock",
		"PutBucketAccelerateConfiguration":   "PutAccelerateConfiguration",
		"PutBucketLifecycleConfiguration":    "PutBucketLifecycle",
		"PutBucketNotificationConfiguration": "PutBucketNotification",
		"PutObjectLockConfiguration":         "PutBucketObjectLockConfiguration",
		"PutPublicAccessBlock":               "PutBucketPublicAccessBlock",
	},

	Rules: []Rule{
		{
			Type:     "aws_s3_bucket",
			Identity: Fields{"bucket": {{"request.bucketName", ""}}},
			Calls: []string{
				"CreateBucket", "DeleteBucket", "DeleteBucketCors", "DeleteBucketEncryption", "DeleteBucketLifecycle", "DeleteBucketPolicy",
				"DeleteBucketReplication", "DeleteBucketTagging", "DeleteBucketWebsite", "PutAccelerateConfiguration", "PutBucketAcl",
				"PutBucketCors", "PutBucketEncryption", "PutBucketLifecycle", "PutBucketLogging", "PutBucketObjectLockConfiguration",
				"PutBucketPolicy", "PutBucketReplication", "PutBucketRequestPayment", "PutBucketTagging", "PutBucketVersioning", "PutBucketWebsite",
			},
			Seen: []string{"CreateBucket", "DeleteBucket", "PutBucketEncryption", "PutBucketPolicy", "PutBucketTagging", "PutBucketVersioning"},
		},
		{
			Type:     "aws_s3_bucket",
			Identity: Fields{"bucket": {{"request.resourceArn", BucketOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_s3_bucket_acl",
			Identity: Fields{"bucket": {{"request.bucketName", ""}}},
			Calls:    []string{"PutBucketAcl"},
			GoesWith: []string{"DeleteBucket"},
			Seen:     []string{"DeleteBucket"},
		},
		{
			Type:     "aws_s3_bucket_cors_configuration",
			Identity: Fields{"bucket": {{"request.bucketName", ""}}},
			Calls:    []string{"DeleteBucketCors", "PutBucketCors"},
			GoesWith: []string{"DeleteBucket"},
			Seen:     []string{"DeleteBucket"},
		},
		{
			Type:     "aws_s3_bucket_lifecycle_configuration",
			Identity: Fields{"bucket": {{"request.bucketName", ""}}},
			Calls:    []string{"DeleteBucketLifecycle", "PutBucketLifecycle"},
			GoesWith: []string{"DeleteBucket"},
			Seen:     []string{"DeleteBucket"},
		},
		{
			Type:     "aws_s3_bucket_logging",
			Identity: Fields{"bucket": {{"request.bucketName", ""}}},
			Calls:    []string{"PutBucketLogging"},
			GoesWith: []string{"DeleteBucket"},
			Seen:     []string{"DeleteBucket"},
		},
		{
			Type:     "aws_s3_bucket_metadata_configuration",
			Identity: Fields{"bucket": {{"request.bucketName", ""}}},
			Calls: []string{
				"CreateBucketMetadataConfiguration", "CreateBucketMetadataTableConfiguration", "DeleteBucketMetadataConfiguration",
				"DeleteBucketMetadataTableConfiguration", "UpdateBucketMetadataAnnotationTableConfiguration",
				"UpdateBucketMetadataInventoryTableConfiguration", "UpdateBucketMetadataJournalTableConfiguration",
			},
			GoesWith: []string{"DeleteBucket"},
			Seen:     []string{"DeleteBucket"},
		},
		{
			Type:     "aws_s3_bucket_notification",
			Identity: Fields{"bucket": {{"request.bucketName", ""}}},
			Calls:    []string{"PutBucketNotification"},
			GoesWith: []string{"DeleteBucket"},
			Seen:     []string{"DeleteBucket"},
		},
		{
			Type:     "aws_s3_bucket_ownership_controls",
			Identity: Fields{"bucket": {{"request.bucketName", ""}}},
			Calls:    []string{"DeleteBucketOwnershipControls", "PutBucketOwnershipControls"},
			GoesWith: []string{"DeleteBucket"},
			Seen:     []string{"DeleteBucket"},
		},
		{
			Type:     "aws_s3_bucket_policy",
			Identity: Fields{"bucket": {{"request.bucketName", ""}}},
			Calls:    []string{"DeleteBucketPolicy", "PutBucketPolicy"},
			GoesWith: []string{"DeleteBucket"},
			Seen:     []string{"DeleteBucket", "PutBucketPolicy"},
		},
		{
			Type:     "aws_s3_bucket_public_access_block",
			Identity: Fields{"bucket": {{"request.bucketName", ""}}},
			Calls:    []string{"DeleteBucketPublicAccessBlock", "PutBucketPublicAccessBlock"},
			GoesWith: []string{"DeleteBucket"},
			Seen:     []string{"DeleteBucket", "PutBucketPublicAccessBlock"},
		},
		{
			Type:     "aws_s3_bucket_server_side_encryption_configuration",
			Identity: Fields{"bucket": {{"request.bucketName", ""}}},
			Calls:    []string{"DeleteBucketEncryption", "PutBucketEncryption"},
			GoesWith: []string{"DeleteBucket"},
			Seen:     []string{"DeleteBucket", "PutBucketEncryption"},
		},
		{
			Type:     "aws_s3_bucket_versioning",
			Identity: Fields{"bucket": {{"request.bucketName", ""}}},
			Calls:    []string{"PutBucketVersioning"},
			GoesWith: []string{"DeleteBucket"},
			Seen:     []string{"DeleteBucket", "PutBucketVersioning"},
		},
		{
			Type:     "aws_s3_bucket_website_configuration",
			Identity: Fields{"bucket": {{"request.bucketName", ""}}},
			Calls:    []string{"DeleteBucketWebsite", "PutBucketWebsite"},
			GoesWith: []string{"DeleteBucket"},
			Seen:     []string{"DeleteBucket"},
		},
	},

	Without: map[string]string{
		"aws_s3_bucket_object":                           "CloudTrail's event history has no calls on objects",
		"aws_s3_object":                                  "CloudTrail's event history has no calls on objects",
		"aws_s3_directory_bucket":                        "its calls are recorded by s3express.amazonaws.com, which is not mapped yet",
		"aws_s3_account_public_access_block":             "its calls are recorded in whichever region they were sent to",
		"aws_s3control_bucket":                           "S3 on Outposts is not mapped yet",
		"aws_s3control_multi_region_access_point":        "S3's multi-Region access points are not mapped yet",
		"aws_s3control_multi_region_access_point_routes": "S3's multi-Region access points are not mapped yet",
	},
	Unnamed: map[string][]Form{
		"TagResource":   s3ControlTagged,
		"UntagResource": s3ControlTagged,
	},

	NotMapped: map[string][]string{
		"aws_s3_bucket_abac has no identity": {"PutBucketAbac"},
		"aws_s3_bucket_analytics_configuration has no identity": {
			"DeleteBucketAnalyticsConfiguration", "PutBucketAnalyticsConfiguration",
		},
		"aws_s3_bucket_intelligent_tiering_configuration has no identity": {
			"DeleteBucketIntelligentTieringConfiguration", "PutBucketIntelligentTieringConfiguration",
		},
		"aws_s3_bucket_inventory has no identity": {"DeleteBucketInventoryConfiguration", "PutBucketInventoryConfiguration"},
		"aws_s3_bucket_metric has no identity":    {"DeleteBucketMetricsConfiguration", "PutBucketMetricsConfiguration"},
		"aws_s3_account_public_access_block's calls are recorded in whichever region they were sent to": {
			"PutAccountPublicAccessBlock",
		},
		"aws_s3_access_point and aws_s3control_access_point_policy have no identity": {
			"CreateAccessPoint", "DeleteAccessPoint", "DeleteAccessPointPolicy",
			"PutAccessPointPolicy", "PutAccessPointPublicAccessBlock",
		},
		"aws_s3control_object_lambda_access_point has no identity": {
			"CreateAccessPointForObjectLambda", "DeleteAccessPointForObjectLambda", "DeleteAccessPointPolicyForObjectLambda",
			"PutAccessPointConfigurationForObjectLambda", "PutAccessPointPolicyForObjectLambda",
		},
		"the aws_s3control_access_grant resources have no identity": {
			"AssociateAccessGrantsIdentityCenter", "CreateAccessGrant", "CreateAccessGrantsInstance",
			"CreateAccessGrantsLocation", "DeleteAccessGrant", "DeleteAccessGrantsInstance",
			"DeleteAccessGrantsInstanceResourcePolicy", "DeleteAccessGrantsLocation", "DissociateAccessGrantsIdentityCenter",
			"PutAccessGrantsInstanceResourcePolicy", "UpdateAccessGrantsLocation",
		},
		"aws_s3control_storage_lens_configuration has no identity": {
			"DeleteStorageLensConfiguration", "DeleteStorageLensConfigurationTagging", "PutStorageLensConfiguration",
			"PutStorageLensConfigurationTagging",
		},
		"no resource type manages it": {
			"CreateJob", "CreateStorageLensGroup", "DeleteJobTagging",
			"DeleteStorageLensGroup", "PutBucketDefaultStorageClass", "PutJobTagging",
			"UpdateJobPriority", "UpdateJobStatus", "UpdateStorageLensGroup",
		},
		"multi-Region access points are not mapped yet": {
			"CreateMultiRegionAccessPoint", "DeleteMultiRegionAccessPoint", "PutMultiRegionAccessPointPolicy", "SubmitMultiRegionAccessPointRoutes",
		},
	},
	Ignored: map[string][]string{
		"it is on objects": {
			"AbortMultipartUpload", "CompleteMultipartUpload", "CopyObject",
			"CreateMultipartUpload", "DeleteObject", "DeleteObjectAnnotation",
			"DeleteObjectTagging", "DeleteObjectVersionAnnotation", "DeleteObjects",
			"PutObject", "PutObjectAcl", "PutObjectAnnotation",
			"PutObjectLegalHold", "PutObjectRetention", "PutObjectTagging",
			"PutObjectVersionAnnotation", "RestoreObject", "UpdateObjectEncryption",
			"UploadPart", "UploadPartCopy",
		},
		"it is a permission and not a call": {
			"InitiateReplication", "ObjectOwnerOverrideToBucketOwner", "PauseReplication",
			"ReplicateDelete", "ReplicateObject", "ReplicateObjectAnnotation",
			"ReplicateTags",
		},
	},
}

// s3ControlTagged are the objects of S3 Control that the tag calls take and
// that have no identity: Storage Lens groups and the instance, locations and
// grants of S3 Access Grants.
var s3ControlTagged = kinds("request.resourceArn", "it has no identity", "storage-lens-group/", "access-grants/")
