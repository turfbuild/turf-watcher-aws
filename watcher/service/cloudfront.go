package service

import "slices"

// CloudFront is global: its calls are recorded in the partition's global
// region, and its ARNs name no region. A distribution is named by its ID, and
// by its ARN in the tag calls. A key value store's ARN has an ID that is not
// its name, so its tags are not matched, and the calls on its keys are data
// events of another event source.
var cloudfront = Service{
	Source: "cloudfront.amazonaws.com",
	Global: true,
	// In the China partition its API signs for cn-northwest-1, and its calls
	// are recorded there, not in cn-north-1 as IAM's are.
	RecordedIn: map[string]string{"aws-cn": "cn-northwest-1"},

	Rules: []Rule{
		{
			// Copying a distribution makes a staging one.
			Type:     "aws_cloudfront_distribution",
			Identity: Fields{"id": {{"response.distribution.id", ""}}},
			Calls:    []string{"CopyDistribution", "CreateDistribution", "CreateDistributionWithTags"},
			Seen:     []string{"CreateDistributionWithTags"},
		},
		{
			Type:     "aws_cloudfront_distribution",
			Identity: Fields{"id": {{"request.id", ""}}},
			Calls: []string{
				"AssociateDistributionWebACL", "DeleteDistribution", "DisassociateDistributionWebACL", "UpdateDistribution",
				"UpdateDistributionWithStagingConfig",
			},
			Seen: []string{"DeleteDistribution", "UpdateDistribution"},
		},
		{
			// An alias or a domain moves to the distribution from another one,
			// which the call does not name.
			Type:     "aws_cloudfront_distribution",
			Identity: Fields{"id": {{"request.targetDistributionId", ""}, {"request.targetResource.distributionId", ""}}},
			Calls:    []string{"AssociateAlias", "UpdateDomainAssociation"},
		},
		{
			Type:     "aws_cloudfront_distribution",
			Identity: Fields{"id": {{"request.resource", DistributionOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_cloudfront_key_value_store",
			Identity: Fields{"name": {{"request.name", ""}}},
			Calls:    []string{"CreateKeyValueStore", "DeleteKeyValueStore", "UpdateKeyValueStore"},
			Seen:     []string{"CreateKeyValueStore", "DeleteKeyValueStore", "UpdateKeyValueStore"},
		},
		{
			Type:     "aws_cloudfront_realtime_log_config",
			Identity: Fields{"arn": {{"request.name", ""}, {"request.aRN", RealtimeLogConfig}}},
			Calls:    []string{"CreateRealtimeLogConfig", "DeleteRealtimeLogConfig", "UpdateRealtimeLogConfig"},
		},
	},
	Unnamed: map[string][]Form{
		"TagResource":   cloudfrontTagged,
		"UntagResource": cloudfrontTagged,
		"UpdateDomainAssociation": {{
			At: "request.targetResource.distributionTenantId", Why: "a domain moved to a distribution tenant names no distribution",
		}},
	},
	Identities: map[string]Fields{
		"aws_cloudfront_realtime_log_config": {"arn": {{"arn", RealtimeLogConfig}}},
	},

	NotMapped: map[string][]string{
		"aws_cloudfront_anycast_ip_list has no identity": {"CreateAnycastIpList", "DeleteAnycastIpList", "UpdateAnycastIpList"},
		"aws_cloudfront_cache_policy has no identity":    {"CreateCachePolicy", "DeleteCachePolicy", "UpdateCachePolicy"},
		"aws_cloudfront_connection_function has no identity": {
			"CreateConnectionFunction", "DeleteConnectionFunction", "PublishConnectionFunction", "UpdateConnectionFunction",
		},
		"aws_cloudfront_connection_group has no identity": {"CreateConnectionGroup", "DeleteConnectionGroup", "UpdateConnectionGroup"},
		"aws_cloudfront_continuous_deployment_policy has no identity": {
			"CreateContinuousDeploymentPolicy", "DeleteContinuousDeploymentPolicy", "UpdateContinuousDeploymentPolicy",
		},
		"aws_cloudfront_distribution_tenant has no identity": {
			"AssociateDistributionTenantWebACL", "CreateDistributionTenant", "CreateInvalidationForDistributionTenant",
			"DeleteDistributionTenant", "DisassociateDistributionTenantWebACL", "UpdateDistributionTenant",
		},
		"aws_cloudfront_field_level_encryption_config has no identity": {
			"CreateFieldLevelEncryptionConfig", "DeleteFieldLevelEncryptionConfig", "UpdateFieldLevelEncryptionConfig",
		},
		"aws_cloudfront_field_level_encryption_profile has no identity": {
			"CreateFieldLevelEncryptionProfile", "DeleteFieldLevelEncryptionProfile", "UpdateFieldLevelEncryptionProfile",
		},
		"aws_cloudfront_function has no identity":                {"CreateFunction", "DeleteFunction", "PublishFunction", "UpdateFunction"},
		"aws_cloudfront_key_group has no identity":               {"CreateKeyGroup", "DeleteKeyGroup", "UpdateKeyGroup"},
		"aws_cloudfront_monitoring_subscription has no identity": {"CreateMonitoringSubscription", "DeleteMonitoringSubscription"},
		"aws_cloudfront_origin_access_control has no identity":   {"CreateOriginAccessControl", "DeleteOriginAccessControl", "UpdateOriginAccessControl"},
		"aws_cloudfront_origin_access_identity has no identity": {
			"CreateCloudFrontOriginAccessIdentity", "DeleteCloudFrontOriginAccessIdentity", "UpdateCloudFrontOriginAccessIdentity",
		},
		"aws_cloudfront_origin_request_policy has no identity": {"CreateOriginRequestPolicy", "DeleteOriginRequestPolicy", "UpdateOriginRequestPolicy"},
		"aws_cloudfront_public_key has no identity":            {"CreatePublicKey", "DeletePublicKey", "UpdatePublicKey"},
		"aws_cloudfront_response_headers_policy has no identity": {
			"CreateResponseHeadersPolicy", "DeleteResponseHeadersPolicy", "UpdateResponseHeadersPolicy",
		},
		"aws_cloudfront_trust_store has no identity": {"CreateTrustStore", "DeleteTrustStore", "UpdateTrustStore"},
		"aws_cloudfront_vpc_origin has no identity":  {"CreateVpcOrigin", "DeleteVpcOrigin", "UpdateVpcOrigin"},
		"no resource type manages a streaming distribution, a savings plan or a resource policy": {
			"CreateSavingsPlan", "CreateStreamingDistribution", "CreateStreamingDistributionWithTags", "DeleteResourcePolicy",
			"DeleteStreamingDistribution", "PutResourcePolicy", "UpdateSavingsPlan", "UpdateStreamingDistribution",
		},
	},
	Ignored: map[string][]string{
		"it invalidates a cache or tests a function, and configures nothing": {
			"CreateInvalidation", "TestConnectionFunction", "TestFunction",
		},
		"it is a permission and not a call": {"AllowVendedLogDeliveryForResource"},
	},
}

// cloudfrontTagged are the kinds of ARN that the tag calls take and no rule
// reads.
var cloudfrontTagged = slices.Concat(
	kinds("request.resource", "a key value store is tagged by its ARN, which has an ID and not the store's name", "key-value-store/"),
	kinds("request.resource", "it has no identity",
		"anycast-ip-list/", "connection-group/", "distribution-tenant/", "trust-store/", "vpcorigin/"),
)
