package service

import "testing"

func TestWAFv2Model(t *testing.T) {
	const (
		arn = "arn:aws:wafv2:us-west-2:111122223333:"
		set = "wafv2_ip_set id=a1b2 name=blocked scope=REGIONAL"
	)
	testModelled(t, wafv2, []modelled{
		{"CreateIPSet", `{"name":"blocked","scope":"REGIONAL","iPAddressVersion":"IPV4","addresses":["192.0.2.0/24"]}`,
			`{"summary":{"name":"blocked","id":"a1b2","aRN":"` + arn + `regional/ipset/blocked/a1b2"}}`, set},
		{"UpdateIPSet", `{"name":"blocked","scope":"REGIONAL","id":"a1b2","addresses":[],"lockToken":"t"}`, "", set},
		{"DeleteIPSet", `{"name":"blocked","scope":"CLOUDFRONT","id":"a1b2","lockToken":"t"}`, "", "wafv2_ip_set id=a1b2 name=blocked scope=CLOUDFRONT"},
		// The scope is in the ARN as regional or global.
		{"TagResource", `{"resourceARN":"` + arn + `regional/ipset/blocked/a1b2","tags":[{"key":"a","value":"b"}]}`, "", set},
		{"UntagResource", `{"resourceARN":"arn:aws:wafv2:us-east-1:111122223333:global/ipset/blocked/a1b2","tagKeys":["a"]}`, "",
			"wafv2_ip_set id=a1b2 name=blocked scope=CLOUDFRONT"},
		{"TagResource", `{"resourceARN":"` + arn + `regional/webacl/edge/c3d4"}`, "", "unnamed"},
		// The rules of a web ACL are written together.
		{"UpdateWebACL", `{"name":"edge","scope":"REGIONAL","id":"c3d4","defaultAction":{"allow":{}},"rules":[{"name":"r1"}],"lockToken":"t"}`, "",
			"+wafv2_web_acl_rule web_acl_id=c3d4 web_acl_name=edge web_acl_scope=REGIONAL"},
		{"DeleteWebACL", `{"name":"edge","scope":"CLOUDFRONT","id":"c3d4","lockToken":"t"}`, "",
			"+wafv2_web_acl_rule web_acl_id=c3d4 web_acl_name=edge web_acl_scope=CLOUDFRONT"},
		{"CreateWebACL", `{"name":"edge","scope":"REGIONAL"}`, "", "not_mapped"},
	})
}

// A rule's identity has the web ACL's ARN, and is compared by the ACL's name,
// ID and scope in it.
func TestWAFv2Identity(t *testing.T) {
	got := Default.Identity("aws_wafv2_web_acl_rule", map[string]any{
		"name": "r1", "web_acl_arn": "arn:aws:wafv2:us-east-1:111122223333:global/webacl/edge/c3d4",
	})
	if got["name"] != "r1" || got["web_acl_id"] != "c3d4" || got["web_acl_name"] != "edge" || got["web_acl_scope"] != "CLOUDFRONT" {
		t.Errorf("%v", got)
	}
}
