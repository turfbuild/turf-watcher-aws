package service

import "testing"

func TestS3Events(t *testing.T) {
	testEvents(t, s3, map[string]string{
		"CreateBucket": "s3_bucket bucket=example-pipelines-state-111122223333",
		"DeleteBucket": lines(
			"+s3_bucket_acl bucket=issuer-example-f92a05",
			"+s3_bucket_cors_configuration bucket=issuer-example-f92a05",
			"+s3_bucket_lifecycle_configuration bucket=issuer-example-f92a05",
			"+s3_bucket_logging bucket=issuer-example-f92a05",
			"+s3_bucket_metadata_configuration bucket=issuer-example-f92a05",
			"+s3_bucket_notification bucket=issuer-example-f92a05",
			"+s3_bucket_ownership_controls bucket=issuer-example-f92a05",
			"+s3_bucket_policy bucket=issuer-example-f92a05",
			"+s3_bucket_public_access_block bucket=issuer-example-f92a05",
			"+s3_bucket_server_side_encryption_configuration bucket=issuer-example-f92a05",
			"+s3_bucket_versioning bucket=issuer-example-f92a05",
			"+s3_bucket_website_configuration bucket=issuer-example-f92a05",
			"s3_bucket bucket=issuer-example-f92a05",
		),
		"PutBucketEncryption": lines(
			"s3_bucket bucket=example-pipelines-state-111122223333",
			"s3_bucket_server_side_encryption_configuration bucket=example-pipelines-state-111122223333",
		),
		"PutBucketPolicy": lines(
			"s3_bucket bucket=issuer-example-f92a05",
			"s3_bucket_policy bucket=issuer-example-f92a05",
		),
		"PutBucketPublicAccessBlock": "s3_bucket_public_access_block bucket=example-pipelines-state-111122223333",
		"PutBucketTagging":           "s3_bucket bucket=issuer-example-f92a05",
		"PutBucketVersioning": lines(
			"s3_bucket bucket=example-pipelines-state-111122223333",
			"s3_bucket_versioning bucket=example-pipelines-state-111122223333",
		),
	})
}

func TestS3Model(t *testing.T) {
	testModelled(t, s3, []modelled{
		{"PutBucketAcl", `{"bucketName":"b"}`, "", lines("s3_bucket bucket=b", "s3_bucket_acl bucket=b")},
		{"DeleteBucketCors", `{"bucketName":"b"}`, "", lines("s3_bucket bucket=b", "s3_bucket_cors_configuration bucket=b")},
		{"PutBucketLifecycle", `{"bucketName":"b"}`, "", lines("s3_bucket bucket=b", "s3_bucket_lifecycle_configuration bucket=b")},
		{"PutBucketLogging", `{"bucketName":"b"}`, "", lines("s3_bucket bucket=b", "s3_bucket_logging bucket=b")},
		{"PutBucketWebsite", `{"bucketName":"b"}`, "", lines("s3_bucket bucket=b", "s3_bucket_website_configuration bucket=b")},
		{"PutBucketNotification", `{"bucketName":"b"}`, "", "s3_bucket_notification bucket=b"},
		{"PutBucketOwnershipControls", `{"bucketName":"b"}`, "", "s3_bucket_ownership_controls bucket=b"},
		{"DeleteBucketPublicAccessBlock", `{"bucketName":"b"}`, "", "s3_bucket_public_access_block bucket=b"},
		{"UpdateBucketMetadataJournalTableConfiguration", `{"bucketName":"b"}`, "", "s3_bucket_metadata_configuration bucket=b"},
		// The operation's own name, if an event should have it.
		{"PutPublicAccessBlock", `{"bucketName":"b"}`, "", "s3_bucket_public_access_block bucket=b"},
		{"PutAccelerateConfiguration", `{"bucketName":"b"}`, "", "s3_bucket bucket=b"},
		{"TagResource", `{"resourceArn":"arn:aws:s3:::b"}`, "", "s3_bucket bucket=b"},
		{"TagResource", `{"resourceArn":"arn:aws:s3:us-west-2:111122223333:storage-lens-group/g"}`, "", "unnamed"},
		{"PutBucketAbac", `{"bucketName":"b"}`, "", "not_mapped"},
	})
}
