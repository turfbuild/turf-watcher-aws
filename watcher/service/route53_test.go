package service

import "testing"

// The calls of a capture that created, changed and destroyed one object of
// each kind, with the Terraform provider and by hand.
func TestRoute53Events(t *testing.T) {
	testEvents(t, route53, map[string]string{
		"ChangeResourceRecordSets": lines(
			"route53_record name=*.w.example.internal type=TXT zone_id=Z0EXAMPLEZONE00000001",
			"route53_record name=a.example.internal type=A zone_id=Z0EXAMPLEZONE00000001",
			"route53_record name=b.example.internal type=A zone_id=Z0EXAMPLEZONE00000001",
		),
		"ChangeTagsForResource": "route53_zone zone_id=Z0EXAMPLEZONE00000001",
		"CreateHostedZone":      "route53_zone zone_id=Z0EXAMPLEZONE00000001",
		"DeleteHostedZone": lines(
			"+route53_record zone_id=Z0EXAMPLEZONE00000001",
			"+route53_vpc_association_authorization zone_id=Z0EXAMPLEZONE00000001",
			"+route53_zone_association zone_id=Z0EXAMPLEZONE00000001",
			"route53_zone zone_id=Z0EXAMPLEZONE00000001",
		),
		"UpdateHostedZoneComment": "route53_zone zone_id=Z0EXAMPLEZONE00000001",
	})
}

func TestRoute53Model(t *testing.T) {
	testModelled(t, route53, []modelled{
		// Recorded: the provider writes a wildcard as \052, and its deletes name a record with the final dot.
		{"ChangeResourceRecordSets", `{"hostedZoneId":"Z1","changeBatch":{"changes":[{"action":"DELETE",` +
			`"resourceRecordSet":{"name":"\\052.w.example.internal.","type":"TXT"}}]}}`, "", "route53_record name=*.w.example.internal type=TXT zone_id=Z1"},
		{"CreateHostedZone", `{"name":"example.com","callerReference":"r"}`, `{"hostedZone":{"id":"/hostedzone/Z1"}}`, "route53_zone zone_id=Z1"},
		{"UpdateHostedZoneComment", `{"id":"/hostedzone/Z1","comment":"c"}`, "", "route53_zone zone_id=Z1"},
		{"DeleteHostedZone", `{"id":"Z1"}`, "", lines(
			"route53_zone zone_id=Z1", "+route53_record zone_id=Z1", "+route53_vpc_association_authorization zone_id=Z1",
			"+route53_zone_association zone_id=Z1",
		)},
		{"ChangeTagsForResource", `{"resourceType":"hostedzone","resourceId":"Z1"}`, "", "route53_zone zone_id=Z1"},
		{"ChangeTagsForResource", `{"resourceType":"healthcheck","resourceId":"hc-1"}`, "", ""},
		// Each change is one record, and two changes are not mixed.
		{"ChangeResourceRecordSets", `{"hostedZoneId":"/hostedzone/Z1","changeBatch":{"changes":[` +
			`{"action":"UPSERT","resourceRecordSet":{"name":"WWW.example.com.","type":"A"}},` +
			`{"action":"DELETE","resourceRecordSet":{"name":"\\052.example.com","type":"CNAME","setIdentifier":"blue"}}]}}`, "", lines(
			"route53_record name=*.example.com set_identifier=blue type=CNAME zone_id=Z1",
			"route53_record name=www.example.com type=A zone_id=Z1",
		)},
		{"AssociateVPCWithHostedZone", `{"hostedZoneId":"Z1","vPC":{"vPCId":"vpc-1","vPCRegion":"us-west-2"}}`, "", lines(
			"route53_zone zone_id=Z1", "route53_zone_association vpc_id=vpc-1 vpc_region=us-west-2 zone_id=Z1",
		)},
		// AWS documents vPCRegion as optional and no region that it takes then.
		// The call names the zone and the VPC, and every association of the two.
		{"DisassociateVPCFromHostedZone", `{"hostedZoneId":"Z1","vPC":{"vPCId":"vpc-1"}}`, "", lines(
			"route53_zone zone_id=Z1", "+route53_zone_association vpc_id=vpc-1 zone_id=Z1",
		)},
		{"DeleteVPCAssociationAuthorization", `{"hostedZoneId":"Z1","vPC":{"vPCId":"vpc-1","vPCRegion":"us-west-2"}}`, "",
			"route53_vpc_association_authorization vpc_id=vpc-1 zone_id=Z1"},
		{"CreateHealthCheck", `{"callerReference":"r"}`, "", "not_mapped"},
	})
}

// A record's identity is compared in the form in which the provider keeps it.
func TestRoute53Identity(t *testing.T) {
	got := Default.Identity("aws_route53_record", map[string]any{"zone_id": "Z1", "name": "WWW.Example.com.", "type": "A", "set_identifier": nil})
	if want := map[string]string{"zone_id": "Z1", "name": "www.example.com", "type": "A"}; len(got) != 3 || got["name"] != want["name"] || got["zone_id"] != "Z1" {
		t.Errorf("%v, want %v", got, want)
	}
}
