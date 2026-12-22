package service

// OpenSearch Serverless names a policy and a security configuration by their
// type and name, and a collection, a collection group and a VPC endpoint by
// their IDs. A security configuration's calls after its creation take its ID,
// type/account/name, as saml/111122223333/okta. The tag calls take a
// collection's ARN, collection/id, or a collection group's,
// collection-group/id.
var aoss = Service{
	Source: "aoss.amazonaws.com",

	Rules: []Rule{
		{
			Type: "aws_opensearchserverless_access_policy",
			Identity: Fields{
				"name": {{"request.name", ""}},
				"type": {{"request.type", ""}},
			},
			Calls: []string{"CreateAccessPolicy", "DeleteAccessPolicy", "UpdateAccessPolicy"},
		},
		{
			Type:     "aws_opensearchserverless_collection",
			Identity: Fields{"id": {{"response.createCollectionDetail.id", ""}}},
			Calls:    []string{"CreateCollection"},
		},
		{
			Type:     "aws_opensearchserverless_collection",
			Identity: Fields{"id": {{"request.id", ""}}},
			Calls:    []string{"DeleteCollection", "UpdateCollection"},
		},
		{
			Type:     "aws_opensearchserverless_collection",
			Identity: Fields{"id": {{"request.resourceArn", AOSSCollectionOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_opensearchserverless_collection_group",
			Identity: Fields{"id": {{"response.createCollectionGroupDetail.id", ""}}},
			Calls:    []string{"CreateCollectionGroup"},
		},
		{
			Type:     "aws_opensearchserverless_collection_group",
			Identity: Fields{"id": {{"request.id", ""}}},
			Calls:    []string{"DeleteCollectionGroup", "UpdateCollectionGroup"},
		},
		{
			Type:     "aws_opensearchserverless_collection_group",
			Identity: Fields{"id": {{"request.resourceArn", AOSSCollectionGroupOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type: "aws_opensearchserverless_lifecycle_policy",
			Identity: Fields{
				"name": {{"request.name", ""}},
				"type": {{"request.type", ""}},
			},
			Calls: []string{"CreateLifecyclePolicy", "DeleteLifecyclePolicy", "UpdateLifecyclePolicy"},
		},
		{
			Type: "aws_opensearchserverless_security_config",
			Identity: Fields{
				"name": {{"request.name", ""}},
				"type": {{"request.type", ""}},
			},
			Calls: []string{"CreateSecurityConfig"},
		},
		{
			Type: "aws_opensearchserverless_security_config",
			Identity: Fields{
				"name": {{"request.id", AOSSSecurityConfigName}},
				"type": {{"request.id", AOSSSecurityConfigType}},
			},
			Calls: []string{"DeleteSecurityConfig", "UpdateSecurityConfig"},
		},
		{
			Type: "aws_opensearchserverless_security_policy",
			Identity: Fields{
				"name": {{"request.name", ""}},
				"type": {{"request.type", ""}},
			},
			Calls: []string{"CreateSecurityPolicy", "DeleteSecurityPolicy", "UpdateSecurityPolicy"},
		},
		{
			Type:     "aws_opensearchserverless_vpc_endpoint",
			Identity: Fields{"id": {{"response.createVpcEndpointDetail.id", ""}}},
			Calls:    []string{"CreateVpcEndpoint"},
		},
		{
			Type:     "aws_opensearchserverless_vpc_endpoint",
			Identity: Fields{"id": {{"request.id", ""}}},
			Calls:    []string{"DeleteVpcEndpoint", "UpdateVpcEndpoint"},
		},
	},
	Unnamed: map[string][]Form{
		"TagResource":   aossTagged,
		"UntagResource": aossTagged,
	},

	NotMapped: map[string][]string{
		"no resource type manages an index, an ingestion stream or the account's capacity limits": {
			"CreateIndex", "CreateIngestionStream", "DeleteIndex", "DeleteIngestionStream", "UpdateAccountSettings", "UpdateIndex",
		},
	},
	Ignored: map[string][]string{
		"it runs or cancels an ingestion job, and configures nothing": {"CancelIngestionJob", "CreateIngestionJob"},
		"it is a permission and not a call":                           {"APIAccessAll", "DashboardsAccessAll"},
	},
}

// aossTagged are the objects that the tag calls take and that no resource
// type manages.
var aossTagged = kinds("request.resourceArn", "no resource type manages an ingestion stream",
	"collection/*/ingestion-stream/")
