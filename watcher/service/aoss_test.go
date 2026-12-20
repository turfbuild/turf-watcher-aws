package service

import "testing"

func TestOpenSearchServerlessModel(t *testing.T) {
	const arn = "arn:aws:aoss:us-west-2:111122223333:"
	testModelled(t, aoss, []modelled{
		{"CreateCollection", `{"name":"logs","type":"TIMESERIES"}`, `{"createCollectionDetail":{"id":"c0b1c2d3e4f5","name":"logs"}}`,
			"opensearchserverless_collection id=c0b1c2d3e4f5"},
		{"UpdateCollection", `{"id":"c0b1c2d3e4f5","description":"d"}`, "", "opensearchserverless_collection id=c0b1c2d3e4f5"},
		{"DeleteCollection", `{"id":"c0b1c2d3e4f5"}`, "", "opensearchserverless_collection id=c0b1c2d3e4f5"},
		{"TagResource", `{"resourceArn":"` + arn + `collection/c0b1c2d3e4f5","tags":[{"key":"a","value":"b"}]}`, "",
			"opensearchserverless_collection id=c0b1c2d3e4f5"},
		{"UntagResource", `{"resourceArn":"` + arn + `collection-group/g0b1c2d3","tagKeys":["a"]}`, "",
			"opensearchserverless_collection_group id=g0b1c2d3"},
		{"TagResource", `{"resourceArn":"` + arn + `collection/c0b1c2d3e4f5/ingestion-stream/s-1"}`, "", "unnamed"},
		{"CreateCollectionGroup", `{"name":"g","standbyReplicas":"ENABLED"}`, `{"createCollectionGroupDetail":{"id":"g0b1c2d3"}}`,
			"opensearchserverless_collection_group id=g0b1c2d3"},
		{"DeleteCollectionGroup", `{"id":"g0b1c2d3"}`, "", "opensearchserverless_collection_group id=g0b1c2d3"},
		{"CreateAccessPolicy", `{"name":"readers","type":"data","policy":"[]"}`, "", "opensearchserverless_access_policy name=readers type=data"},
		{"UpdateSecurityPolicy", `{"name":"enc","type":"encryption","policyVersion":"v1"}`, "", "opensearchserverless_security_policy name=enc type=encryption"},
		{"DeleteLifecyclePolicy", `{"name":"keep","type":"retention"}`, "", "opensearchserverless_lifecycle_policy name=keep type=retention"},
		// A security configuration is named by its type and name, and then by its ID.
		{"CreateSecurityConfig", `{"name":"okta","type":"saml","samlOptions":{"metadata":"m"}}`, `{"securityConfigDetail":{"id":"saml/111122223333/okta"}}`,
			"opensearchserverless_security_config name=okta type=saml"},
		{"UpdateSecurityConfig", `{"id":"saml/111122223333/okta","configVersion":"v1"}`, "", "opensearchserverless_security_config name=okta type=saml"},
		{"DeleteSecurityConfig", `{"id":"saml/111122223333/okta"}`, "", "opensearchserverless_security_config name=okta type=saml"},
		{"DeleteSecurityConfig", `{"id":"okta"}`, "", "unnamed"},
		{"CreateVpcEndpoint", `{"name":"vpce","vpcId":"vpc-1"}`, `{"createVpcEndpointDetail":{"id":"vpce-0123"}}`, "opensearchserverless_vpc_endpoint id=vpce-0123"},
		{"UpdateVpcEndpoint", `{"id":"vpce-0123"}`, "", "opensearchserverless_vpc_endpoint id=vpce-0123"},
		{"CreateIndex", `{"id":"c0b1c2d3e4f5","indexName":"i"}`, "", "not_mapped"},
		{"CreateIngestionJob", `{}`, "", "ignored"},
	})
}
