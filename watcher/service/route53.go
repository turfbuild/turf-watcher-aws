package service

// Route 53 is global: its calls are recorded in the partition's global region,
// and its identities name no region. A hosted zone's ID comes with
// /hostedzone/ before it or without. A record is named by its zone, name,
// type and set identifier, in the changes of a batch, each of which is one
// record.
var route53 = Service{
	Source: "route53.amazonaws.com",
	Global: true,
	// In the China partition its API signs for cn-northwest-1, and its calls
	// are recorded there, not in cn-north-1 as IAM's are.
	RecordedIn: map[string]string{"aws-cn": "cn-northwest-1"},

	Rules: []Rule{
		{
			Type: "aws_route53_record",
			Identity: Fields{
				"zone_id":        {{"request.hostedZoneId", HostedZone}},
				"name":           {{"request.changeBatch.changes[].resourceRecordSet.name", RecordName}},
				"type":           {{"request.changeBatch.changes[].resourceRecordSet.type", ""}},
				"set_identifier": {{"request.changeBatch.changes[].resourceRecordSet.setIdentifier", ""}},
			},
			Optional: []string{"set_identifier"},
			Calls:    []string{"ChangeResourceRecordSets"},
			Seen:     []string{"ChangeResourceRecordSets"},
		},
		{
			// A zone with records cannot be deleted, but for its NS and SOA ones,
			// which a configuration may hold.
			Type:     "aws_route53_record",
			Identity: Fields{"zone_id": {{"request.id", HostedZone}}},
			GoesWith: []string{"DeleteHostedZone"},
			Seen:     []string{"DeleteHostedZone"},
		},
		{
			Type:     "aws_route53_zone",
			Identity: Fields{"zone_id": {{"response.hostedZone.id", HostedZone}}},
			Calls:    []string{"CreateHostedZone"},
			Seen:     []string{"CreateHostedZone"},
		},
		{
			Type:     "aws_route53_zone",
			Identity: Fields{"zone_id": {{"request.id", HostedZone}}},
			Calls:    []string{"DeleteHostedZone", "UpdateHostedZoneComment"},
			Seen:     []string{"DeleteHostedZone", "UpdateHostedZoneComment"},
		},
		{
			Type:     "aws_route53_zone",
			Identity: Fields{"zone_id": {{"request.hostedZoneId", HostedZone}}},
			Calls: []string{
				"AssociateVPCWithHostedZone", "DisassociateVPCFromHostedZone", "UpdateHostedZoneFeatures", "UpdateHostedZoneTier",
			},
		},
		{
			Type:     "aws_route53_zone",
			Identity: Fields{"zone_id": {{"request.resourceId", HostedZone}}},
			When:     map[string]string{"request.resourceType": "hostedzone"},
			Calls:    []string{"ChangeTagsForResource"},
			Seen:     []string{"ChangeTagsForResource"},
		},
		{
			Type: "aws_route53_zone_association",
			Identity: Fields{
				"zone_id":    {{"request.hostedZoneId", HostedZone}},
				"vpc_id":     {{"request.vPC.vPCId", ""}},
				"vpc_region": {{"request.vPC.vPCRegion", ""}},
			},
			Calls: []string{"AssociateVPCWithHostedZone", "DisassociateVPCFromHostedZone"},
		},
		{
			// AWS documents the VPC's region as optional, and no region that
			// it takes then. The call names every association of the zone and
			// the VPC.
			Type: "aws_route53_zone_association",
			Identity: Fields{
				"zone_id": {{"request.hostedZoneId", HostedZone}},
				"vpc_id":  {{"request.vPC.vPCId", ""}},
			},
			Unless:   []From{{"request.vPC.vPCRegion", ""}},
			GoesWith: []string{"AssociateVPCWithHostedZone", "DisassociateVPCFromHostedZone"},
		},
		{
			Type:     "aws_route53_zone_association",
			Identity: Fields{"zone_id": {{"request.id", HostedZone}}},
			GoesWith: []string{"DeleteHostedZone"},
			Seen:     []string{"DeleteHostedZone"},
		},
		{
			Type: "aws_route53_vpc_association_authorization",
			Identity: Fields{
				"zone_id": {{"request.hostedZoneId", HostedZone}},
				"vpc_id":  {{"request.vPC.vPCId", ""}},
			},
			Calls: []string{"CreateVPCAssociationAuthorization", "DeleteVPCAssociationAuthorization"},
		},
		{
			Type:     "aws_route53_vpc_association_authorization",
			Identity: Fields{"zone_id": {{"request.id", HostedZone}}},
			GoesWith: []string{"DeleteHostedZone"},
			Seen:     []string{"DeleteHostedZone"},
		},
	},
	Identities: map[string]Fields{
		"aws_route53_record": {
			"zone_id":        {{"zone_id", HostedZone}},
			"name":           {{"name", RecordName}},
			"type":           {{"type", ""}},
			"set_identifier": {{"set_identifier", ""}},
		},
	},

	NotMapped: map[string][]string{
		"aws_route53_cidr_collection has no identity":    {"CreateCidrCollection", "DeleteCidrCollection"},
		"aws_route53_cidr_location has no identity":      {"ChangeCidrCollection"},
		"aws_route53_delegation_set has no identity":     {"CreateReusableDelegationSet", "DeleteReusableDelegationSet"},
		"aws_route53_health_check has no identity":       {"CreateHealthCheck", "DeleteHealthCheck", "UpdateHealthCheck"},
		"aws_route53_hosted_zone_dnssec has no identity": {"DisableHostedZoneDNSSEC", "EnableHostedZoneDNSSEC"},
		"aws_route53_key_signing_key has no identity": {
			"ActivateKeySigningKey", "CreateKeySigningKey", "DeactivateKeySigningKey", "DeleteKeySigningKey",
		},
		"aws_route53_query_log has no identity": {"CreateQueryLoggingConfig", "DeleteQueryLoggingConfig"},
		"aws_route53_traffic_policy has no identity": {
			"CreateTrafficPolicy", "CreateTrafficPolicyVersion", "DeleteTrafficPolicy", "UpdateTrafficPolicyComment",
		},
		"aws_route53_traffic_policy_instance has no identity": {
			"CreateTrafficPolicyInstance", "DeleteTrafficPolicyInstance", "UpdateTrafficPolicyInstance",
		},
		"no resource type manages a health check source, an IP guardrail policy or the protection of records": {
			"CreateHealthCheckSource", "CreateIpGuardrailPolicy", "CreateResourceRecordSetProtections", "DeleteHealthCheckSource",
			"DeleteIpGuardrailPolicy", "DeleteResourceRecordSetProtections", "UpdateIpGuardrailPolicy",
		},
	},
}
