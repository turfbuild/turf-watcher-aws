package service

import "testing"

func TestCloudFrontModel(t *testing.T) {
	testModelled(t, cloudfront, []modelled{
		{"CreateDistribution", `{"distributionConfig":{"callerReference":"r"}}`, `{"distribution":{"id":"E1","aRN":"arn:aws:cloudfront::111122223333:distribution/E1"}}`,
			"cloudfront_distribution id=E1"},
		{"UpdateDistribution", `{"distributionConfig":{"callerReference":"r"},"id":"E1","ifMatch":"E2"}`, "", "cloudfront_distribution id=E1"},
		{"CopyDistribution", `{"primaryDistributionId":"E1","staging":true}`, `{"distribution":{"id":"E3"}}`, "cloudfront_distribution id=E3"},
		{"AssociateAlias", `{"targetDistributionId":"E1","alias":"www.example.com"}`, "", "cloudfront_distribution id=E1"},
		{"UpdateDomainAssociation", `{"domain":"www.example.com","targetResource":{"distributionId":"E1"}}`, "", "cloudfront_distribution id=E1"},
		{"UpdateDomainAssociation", `{"domain":"www.example.com","targetResource":{"distributionTenantId":"dt-1"}}`, "", "unnamed"},
		{"TagResource", `{"resource":"arn:aws:cloudfront::111122223333:distribution/E1"}`, "", "cloudfront_distribution id=E1"},
		{"TagResource", `{"resource":"arn:aws:cloudfront::111122223333:key-value-store/0b3c"}`, "", ""},
		{"UpdateKeyValueStore", `{"name":"flags"}`, "", "cloudfront_key_value_store name=flags"},
		{"UpdateRealtimeLogConfig", `{"aRN":"arn:aws:cloudfront::111122223333:realtime-log-config/edge"}`, "", "cloudfront_realtime_log_config arn=edge"},
		{"DeleteRealtimeLogConfig", `{"name":"edge"}`, "", "cloudfront_realtime_log_config arn=edge"},
		{"CreateInvalidation", `{"distributionId":"E1"}`, "", "ignored"},
	})
}
