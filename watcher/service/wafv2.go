package service

// WAF names an IP set and a web ACL by their name, their ID and their scope,
// REGIONAL or CLOUDFRONT; their ARNs have them as regional/ipset/name/id, or
// global/ for CloudFront. A CloudFront scope's calls go to us-east-1, which is
// the region of such an object's identity. A web ACL's rule is named by its
// name and the ACL's ARN, and the calls write the whole list of an ACL's rules:
// each takes every rule of the ACL along. Web ACLs, rule groups and regex
// pattern sets have no identity.
var wafv2 = Service{
	Source: "wafv2.amazonaws.com",

	Rules: []Rule{
		{
			Type: "aws_wafv2_ip_set",
			Identity: Fields{
				"id":    {{"response.summary.id", ""}},
				"name":  {{"request.name", ""}},
				"scope": {{"request.scope", ""}},
			},
			Calls: []string{"CreateIPSet"},
			Seen:  []string{"CreateIPSet"},
		},
		{
			Type: "aws_wafv2_ip_set",
			Identity: Fields{
				"id":    {{"request.id", ""}},
				"name":  {{"request.name", ""}},
				"scope": {{"request.scope", ""}},
			},
			Calls: []string{"DeleteIPSet", "UpdateIPSet"},
			Seen:  []string{"DeleteIPSet", "UpdateIPSet"},
		},
		{
			Type: "aws_wafv2_ip_set",
			Identity: Fields{
				"id":    {{"request.resourceARN", WAFv2IPSetIDOfARN}},
				"name":  {{"request.resourceARN", WAFv2IPSetNameOfARN}},
				"scope": {{"request.resourceARN", WAFv2IPSetScopeOfARN}},
			},
			Calls: []string{"TagResource", "UntagResource"},
			Seen:  []string{"TagResource", "UntagResource"},
		},
		{
			Type: "aws_wafv2_web_acl_rule",
			Identity: Fields{
				"web_acl_id":    {{"request.id", ""}},
				"web_acl_name":  {{"request.name", ""}},
				"web_acl_scope": {{"request.scope", ""}},
			},
			GoesWith: []string{"DeleteWebACL", "UpdateWebACL"},
			Seen:     []string{"DeleteWebACL", "UpdateWebACL"},
		},
	},
	Identities: map[string]Fields{
		"aws_wafv2_web_acl_rule": {
			"name":          {{"name", ""}},
			"web_acl_id":    {{"web_acl_arn", WAFv2WebACLIDOfARN}},
			"web_acl_name":  {{"web_acl_arn", WAFv2WebACLNameOfARN}},
			"web_acl_scope": {{"web_acl_arn", WAFv2WebACLScopeOfARN}},
		},
	},
	Unnamed: map[string][]Form{
		"TagResource":   wafv2Tagged,
		"UntagResource": wafv2Tagged,
	},

	NotMapped: map[string][]string{
		"aws_wafv2_api_key has no identity":           {"CreateAPIKey", "DeleteAPIKey"},
		"aws_wafv2_regex_pattern_set has no identity": {"CreateRegexPatternSet", "DeleteRegexPatternSet", "UpdateRegexPatternSet"},
		"aws_wafv2_rule_group has no identity":        {"CreateRuleGroup", "DeleteRuleGroup", "UpdateRuleGroup"},
		"aws_wafv2_web_acl has no identity, and Firewall Manager's rule groups are not rules": {
			"CreateWebACL", "DeleteFirewallManagerRuleGroups",
		},
		"aws_wafv2_web_acl_association has no identity":           {"AssociateWebACL", "DisassociateWebACL"},
		"aws_wafv2_web_acl_logging_configuration has no identity": {"DeleteLoggingConfiguration", "PutLoggingConfiguration"},
		"no resource type manages a rule group's permission policy or a managed rule set": {
			"DeletePermissionPolicy", "PutManagedRuleSetVersions", "PutPermissionPolicy", "UpdateManagedRuleSetVersionExpiryDate",
		},
	},
	Ignored: map[string][]string{
		"it is a permission and not a call": {"DisassociateFirewallManager", "PutFirewallManagerRuleGroups"},
	},
}

// wafv2Tagged are the objects that the tag calls take and that have no
// identity.
var wafv2Tagged = kinds("request.resourceARN", "web ACLs, rule groups, regex pattern sets and managed rule sets have no identity",
	"regional/webacl/", "global/webacl/", "regional/rulegroup/", "global/rulegroup/", "regional/regexpatternset/",
	"global/regexpatternset/", "regional/managedruleset/", "global/managedruleset/")
