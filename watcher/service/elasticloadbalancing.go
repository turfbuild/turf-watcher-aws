package service

import "slices"

// Both kinds of load balancer record their calls as elasticloadbalancing,
// and some calls have one name in both APIs. A Classic Load Balancer is named
// by its name (loadBalancerName), and the newer kinds by their ARNs
// (loadBalancerArn), so a call names one kind or the other. Each type of the
// newer kinds has two names, aws_lb and aws_alb. A listener's ARN has its
// load balancer's, and a rule's its listener's: they are compared by both,
// so that deleting a load balancer or a listener takes them along.
var elasticloadbalancing = Service{
	Source: "elasticloadbalancing.amazonaws.com",

	Rules: slices.Concat(
		[]Rule{
			{
				Type:     "aws_elb",
				Identity: Fields{"name": {{"request.loadBalancerName", ""}}},
				Calls: []string{
					"ApplySecurityGroupsToLoadBalancer", "AttachLoadBalancerToSubnets", "ConfigureHealthCheck", "CreateLoadBalancer",
					"CreateLoadBalancerListeners", "DeleteLoadBalancer", "DeleteLoadBalancerListeners",
					"DeregisterInstancesFromLoadBalancer", "DetachLoadBalancerFromSubnets", "DisableAvailabilityZonesForLoadBalancer",
					"EnableAvailabilityZonesForLoadBalancer", "ModifyLoadBalancerAttributes", "RegisterInstancesWithLoadBalancer",
					"SetLoadBalancerListenerSSLCertificate",
				},
				Seen: []string{"ConfigureHealthCheck", "CreateLoadBalancer", "CreateLoadBalancerListeners", "DeleteLoadBalancer", "EnableAvailabilityZonesForLoadBalancer", "ModifyLoadBalancerAttributes"},
			},
			{
				Type:     "aws_elb",
				Identity: Fields{"name": {{"request.loadBalancerNames[]", ""}}},
				Calls:    []string{"AddTags", "RemoveTags"},
				Seen:     []string{"AddTags", "RemoveTags"},
			},
			{
				Type:     "aws_lb_trust_store",
				Identity: Fields{"arn": {{"response.trustStores[].trustStoreArn", ""}}},
				Calls:    []string{"CreateTrustStore"},
			},
			{
				Type:     "aws_lb_trust_store",
				Identity: Fields{"arn": {{"request.trustStoreArn", ""}}},
				Calls:    []string{"DeleteTrustStore", "ModifyTrustStore"},
			},
			{
				Type:     "aws_lb_trust_store",
				Identity: Fields{"arn": {{"request.resourceArns[]", TrustStoreARN}}},
				Calls:    []string{"AddTags", "RemoveTags"},
				Seen:     []string{"AddTags", "RemoveTags"},
			},
		},
		loadBalancer("aws_lb"), loadBalancer("aws_alb"),
		listener("aws_lb_listener"), listener("aws_alb_listener"),
		listenerRule("aws_lb_listener_rule"), listenerRule("aws_alb_listener_rule"),
		targetGroup("aws_lb_target_group"), targetGroup("aws_alb_target_group"),
		targetGroupAttachment("aws_lb_target_group_attachment"), targetGroupAttachment("aws_alb_target_group_attachment"),
	),
	Identities: map[string]Fields{
		"aws_lb_listener":       listenerIdentity,
		"aws_alb_listener":      listenerIdentity,
		"aws_lb_listener_rule":  listenerRuleIdentity,
		"aws_alb_listener_rule": listenerRuleIdentity,
	},

	NotMapped: map[string][]string{
		"aws_lb_listener_certificate has no identity":   {"AddListenerCertificates", "RemoveListenerCertificates"},
		"aws_lb_trust_store_revocation has no identity": {"AddTrustStoreRevocations", "RemoveTrustStoreRevocations"},
		"a Classic Load Balancer's policies have no identity": {
			"CreateAppCookieStickinessPolicy", "CreateLBCookieStickinessPolicy", "CreateLoadBalancerPolicy", "DeleteLoadBalancerPolicy",
			"SetLoadBalancerPoliciesForBackendServer", "SetLoadBalancerPoliciesOfListener",
		},
		"no resource type manages the association of a shared trust store": {"DeleteSharedTrustStoreAssociation"},
		"it is in neither API's model": {
			"AssociateCertificate", "CancelProxyVersionUpdate", "CreateProxy", "CreateProxyWafAssociation", "DeleteProxy",
			"DeleteProxyWafAssociation", "DisassociateCertificate", "SetWebAcl", "TagResource", "UntagResource",
			"UpdateProxyAttributes", "UpdateProxyConfiguration", "UpdateProxyNetworkConfiguration", "UpdateProxyVersion",
		},
	},
	Ignored: map[string][]string{
		"it is a permission and not a call": {
			"AllowVendedLogDeliveryForResource", "CreateWebACLAssociation", "DeleteWebACLAssociation",
		},
	},
}

func loadBalancer(typ string) []Rule {
	return []Rule{
		{
			Type:     typ,
			Identity: Fields{"arn": {{"response.loadBalancers[].loadBalancerArn", ""}}},
			Calls:    []string{"CreateLoadBalancer"},
			Seen:     []string{"CreateLoadBalancer"},
		},
		{
			Type:     typ,
			Identity: Fields{"arn": {{"request.loadBalancerArn", ""}}},
			Calls: []string{
				"DeleteLoadBalancer", "ModifyCapacityReservation", "ModifyIpPools", "ModifyLoadBalancerAttributes",
				"SetIpAddressType", "SetSecurityGroups", "SetSubnets",
			},
			Seen: []string{"DeleteLoadBalancer", "ModifyLoadBalancerAttributes"},
		},
		{
			Type:     typ,
			Identity: Fields{"arn": {{"request.resourceArns[]", LoadBalancerARN}}},
			Calls:    []string{"AddTags", "RemoveTags"},
			Seen:     []string{"AddTags", "RemoveTags"},
		},
	}
}

var listenerIdentity = Fields{
	"arn":           {{"arn", ""}},
	"load_balancer": {{"arn", LoadBalancerOfListenerARN}},
}

func listener(typ string) []Rule {
	return []Rule{
		{
			Type: typ,
			Identity: Fields{
				"arn":           {{"response.listeners[].listenerArn", ""}},
				"load_balancer": {{"response.listeners[].listenerArn", LoadBalancerOfListenerARN}},
			},
			Calls: []string{"CreateListener"},
			Seen:  []string{"CreateListener"},
		},
		{
			Type: typ,
			Identity: Fields{
				"arn":           {{"request.listenerArn", ListenerARN}},
				"load_balancer": {{"request.listenerArn", LoadBalancerOfListenerARN}},
			},
			Calls: []string{"DeleteListener", "ModifyListener", "ModifyListenerAttributes"},
			Seen:  []string{"DeleteListener", "ModifyListener"},
		},
		{
			Type: typ,
			Identity: Fields{
				"arn":           {{"request.resourceArns[]", ListenerARN}},
				"load_balancer": {{"request.resourceArns[]", LoadBalancerOfListenerARN}},
			},
			Calls: []string{"AddTags", "RemoveTags"},
			Seen:  []string{"AddTags", "RemoveTags"},
		},
		{
			Type:     typ,
			Identity: Fields{"load_balancer": {{"request.loadBalancerArn", ""}}},
			GoesWith: []string{"DeleteLoadBalancer"},
			Seen:     []string{"DeleteLoadBalancer"},
		},
	}
}

var listenerRuleIdentity = Fields{
	"arn":           {{"arn", ""}},
	"listener":      {{"arn", ListenerOfRuleARN}},
	"load_balancer": {{"arn", LoadBalancerOfRuleARN}},
}

func listenerRule(typ string) []Rule {
	byARN := func(path string, calls, seen []string) Rule {
		return Rule{
			Type: typ,
			Identity: Fields{
				"arn":           {{path, ListenerRuleARN}},
				"listener":      {{path, ListenerOfRuleARN}},
				"load_balancer": {{path, LoadBalancerOfRuleARN}},
			},
			Calls: calls,
			Seen:  seen,
		}
	}
	return []Rule{
		byARN("response.rules[].ruleArn", []string{"CreateRule"}, []string{"CreateRule"}),
		byARN("request.ruleArn", []string{"DeleteRule", "ModifyRule"}, []string{"DeleteRule", "ModifyRule"}),
		byARN("request.rulePriorities[].ruleArn", []string{"SetRulePriorities"}, nil),
		byARN("request.resourceArns[]", []string{"AddTags", "RemoveTags"}, []string{"AddTags", "RemoveTags"}),
		{
			Type:     typ,
			Identity: Fields{"listener": {{"request.listenerArn", ""}}},
			GoesWith: []string{"DeleteListener"},
			Seen:     []string{"DeleteListener"},
		},
		{
			Type:     typ,
			Identity: Fields{"load_balancer": {{"request.loadBalancerArn", ""}}},
			GoesWith: []string{"DeleteLoadBalancer"},
			Seen:     []string{"DeleteLoadBalancer"},
		},
	}
}

func targetGroup(typ string) []Rule {
	return []Rule{
		{
			Type:     typ,
			Identity: Fields{"arn": {{"response.targetGroups[].targetGroupArn", ""}}},
			Calls:    []string{"CreateTargetGroup"},
			Seen:     []string{"CreateTargetGroup"},
		},
		{
			Type:     typ,
			Identity: Fields{"arn": {{"request.targetGroupArn", ""}}},
			Calls:    []string{"DeleteTargetGroup", "ModifyTargetGroup", "ModifyTargetGroupAttributes"},
			Seen:     []string{"DeleteTargetGroup", "ModifyTargetGroupAttributes"},
		},
		{
			Type:     typ,
			Identity: Fields{"arn": {{"request.resourceArns[]", TargetGroupARN}}},
			Calls:    []string{"AddTags", "RemoveTags"},
			Seen:     []string{"AddTags", "RemoveTags"},
		},
	}
}

// targetGroupAttachment: a target is registered with a port and a zone or
// without, and the identity has the port that the provider read back, which
// may be the target group's. A call matches every attachment of the target
// in the group.
func targetGroupAttachment(typ string) []Rule {
	return []Rule{
		{
			Type: typ,
			Identity: Fields{
				"target_group_arn": {{"request.targetGroupArn", ""}},
				"target_id":        {{"request.targets[].id", ""}},
			},
			GoesWith: []string{"DeregisterTargets", "RegisterTargets"},
		},
		{
			Type:     typ,
			Identity: Fields{"target_group_arn": {{"request.targetGroupArn", ""}}},
			GoesWith: []string{"DeleteTargetGroup"},
			Seen:     []string{"DeleteTargetGroup"},
		},
	}
}
