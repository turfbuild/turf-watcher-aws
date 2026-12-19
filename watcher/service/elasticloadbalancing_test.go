package service

import (
	"slices"
	"testing"
)

func TestElasticLoadBalancingModel(t *testing.T) {
	const (
		arn      = "arn:aws:elasticloadbalancing:us-west-2:111122223333:"
		lb       = arn + "loadbalancer/app/web/50dc6c495c0c9188"
		listener = arn + "listener/app/web/50dc6c495c0c9188/f2f7dc8efc522ab2"
		rule     = arn + "listener-rule/app/web/50dc6c495c0c9188/f2f7dc8efc522ab2/9683b2d02a6cabee"
		tg       = arn + "targetgroup/web/73e2d6bc24d8a067"
		store    = arn + "truststore/corp/73e2d6bc24d8a067"
	)
	both := func(typ string, attrs ...string) []string {
		var out []string
		for _, prefix := range []string{"lb", "alb"} {
			s := prefix + typ
			for _, a := range attrs {
				s += " " + a
			}
			out = append(out, s)
		}
		return out
	}
	testModelled(t, elasticloadbalancing, []modelled{
		// A Classic Load Balancer is named by its name, and the others by their ARNs.
		{"CreateLoadBalancer", `{"loadBalancerName":"classic","listeners":[]}`, `{"dNSName":"classic-1.us-west-2.elb.amazonaws.com"}`, "elb name=classic"},
		{"CreateLoadBalancer", `{"name":"web","type":"application"}`, `{"loadBalancers":[{"loadBalancerArn":"` + lb + `"}]}`, lines(both("", "arn="+lb)...)},
		{"DeleteLoadBalancer", `{"loadBalancerName":"classic"}`, "", "elb name=classic"},
		{"DeleteLoadBalancer", `{"loadBalancerArn":"` + lb + `"}`, "", lines(
			"lb arn="+lb, "alb arn="+lb, "+lb_listener load_balancer="+lb, "+alb_listener load_balancer="+lb,
			"+lb_listener_rule load_balancer="+lb, "+alb_listener_rule load_balancer="+lb,
		)},
		{"DeleteListener", `{"listenerArn":"` + listener + `"}`, "", lines(
			append(both("_listener", "arn="+listener, "load_balancer="+lb), "+lb_listener_rule listener="+listener, "+alb_listener_rule listener="+listener)...,
		)},
		{"DeleteTargetGroup", `{"targetGroupArn":"` + tg + `"}`, "", lines(
			append(both("_target_group", "arn="+tg), "+lb_target_group_attachment target_group_arn="+tg, "+alb_target_group_attachment target_group_arn="+tg)...,
		)},
		{"AddTags", `{"loadBalancerNames":["classic"],"tags":[]}`, "", "elb name=classic"},
		{"AddTags", `{"resourceArns":["` + lb + `","` + tg + `"]}`, "", lines(slices.Concat(both("", "arn="+lb), both("_target_group", "arn="+tg))...)},
		{"RemoveTags", `{"resourceArns":["` + rule + `"]}`, "", lines(both("_listener_rule", "arn="+rule, "listener="+listener, "load_balancer="+lb)...)},
		{"RemoveTags", `{"resourceArns":["` + store + `"]}`, "", "lb_trust_store arn=" + store},
		{"CreateListener", `{"loadBalancerArn":"` + lb + `"}`, `{"listeners":[{"listenerArn":"` + listener + `"}]}`, lines(both("_listener", "arn="+listener, "load_balancer="+lb)...)},
		{"ModifyListener", `{"listenerArn":"` + listener + `"}`, "", lines(both("_listener", "arn="+listener, "load_balancer="+lb)...)},
		{"SetRulePriorities", `{"rulePriorities":[{"ruleArn":"` + rule + `","priority":5}]}`, "", lines(both("_listener_rule", "arn="+rule, "listener="+listener, "load_balancer="+lb)...)},
		{"ModifyTargetGroupAttributes", `{"targetGroupArn":"` + tg + `"}`, "", lines(both("_target_group", "arn="+tg)...)},
		{"RegisterTargets", `{"targetGroupArn":"` + tg + `","targets":[{"id":"i-1","port":80},{"id":"i-2"}]}`, "", lines(
			"+lb_target_group_attachment target_group_arn="+tg+" target_id=i-1", "+alb_target_group_attachment target_group_arn="+tg+" target_id=i-1",
			"+lb_target_group_attachment target_group_arn="+tg+" target_id=i-2", "+alb_target_group_attachment target_group_arn="+tg+" target_id=i-2",
		)},
		{"SetLoadBalancerPoliciesOfListener", `{"loadBalancerName":"classic"}`, "", "ignored"},
	})
}
