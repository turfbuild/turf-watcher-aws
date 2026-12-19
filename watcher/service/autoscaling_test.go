package service

import "testing"

// The calls of a capture that created, changed and destroyed one object of
// each kind, with the Terraform provider and by hand.
func TestAutoScalingEvents(t *testing.T) {
	testEvents(t, autoscaling, map[string]string{
		"CreateAutoScalingGroup": "autoscaling_group name=example-asg",
		"CreateOrUpdateTags":     "autoscaling_group name=example-asg",
		"DeleteAutoScalingGroup": lines(
			"+autoscaling_lifecycle_hook autoscaling_group_name=example-asg",
			"+autoscaling_policy autoscaling_group_name=example-asg",
			"+autoscaling_schedule autoscaling_group_name=example-asg",
			"autoscaling_group name=example-asg",
		),
		"DeleteLifecycleHook":           "autoscaling_lifecycle_hook autoscaling_group_name=example-asg name=example-hook",
		"DeletePolicy":                  "autoscaling_policy autoscaling_group_name=example-asg name=example-policy",
		"DeleteScheduledAction":         "autoscaling_schedule autoscaling_group_name=example-asg scheduled_action_name=example-schedule",
		"DeleteTags":                    "autoscaling_group name=example-asg",
		"PutLifecycleHook":              "autoscaling_lifecycle_hook autoscaling_group_name=example-asg name=example-hook",
		"PutScalingPolicy":              "autoscaling_policy autoscaling_group_name=example-asg name=example-policy",
		"PutScheduledUpdateGroupAction": "autoscaling_schedule autoscaling_group_name=example-asg scheduled_action_name=example-schedule",
		"UpdateAutoScalingGroup":        "autoscaling_group name=example-asg",
	})
}

func TestAutoScalingModel(t *testing.T) {
	const policy = "arn:aws:autoscaling:us-west-2:111122223333:scalingPolicy:c322761b-3172-4d56-9a21-0ed9d6161d67:autoScalingGroupName/web:policyName/scale-out"
	testModelled(t, autoscaling, []modelled{
		{"CreateAutoScalingGroup", `{"autoScalingGroupName":"web","minSize":1,"maxSize":3}`, "", "autoscaling_group name=web"},
		{"SetDesiredCapacity", `{"autoScalingGroupName":"web","desiredCapacity":2}`, "", "autoscaling_group name=web"},
		{"CreateOrUpdateTags", `{"tags":[{"resourceId":"web","resourceType":"auto-scaling-group","key":"a","value":"b"}]}`, "", "autoscaling_group name=web"},
		{"DeleteAutoScalingGroup", `{"autoScalingGroupName":"web","forceDelete":true}`, "", lines(
			"autoscaling_group name=web", "+autoscaling_lifecycle_hook autoscaling_group_name=web", "+autoscaling_policy autoscaling_group_name=web",
			"+autoscaling_schedule autoscaling_group_name=web",
		)},
		{"PutScalingPolicy", `{"autoScalingGroupName":"web","policyName":"scale-out"}`, "", "autoscaling_policy autoscaling_group_name=web name=scale-out"},
		// A policy is deleted by its name and group, or by its ARN.
		{"DeletePolicy", `{"policyName":"` + policy + `"}`, "", "autoscaling_policy autoscaling_group_name=web name=scale-out"},
		{"PutLifecycleHook", `{"autoScalingGroupName":"web","lifecycleHookName":"drain"}`, "", "autoscaling_lifecycle_hook autoscaling_group_name=web name=drain"},
		{"BatchDeleteScheduledAction", `{"autoScalingGroupName":"web","scheduledActionNames":["night","day"]}`, "", lines(
			"autoscaling_schedule autoscaling_group_name=web scheduled_action_name=day", "autoscaling_schedule autoscaling_group_name=web scheduled_action_name=night",
		)},
		{"BatchPutScheduledUpdateGroupAction", `{"autoScalingGroupName":"web","scheduledUpdateGroupActions":[{"scheduledActionName":"night"}]}`, "",
			"autoscaling_schedule autoscaling_group_name=web scheduled_action_name=night"},
		{"CreateLaunchConfiguration", `{"launchConfigurationName":"lc-1"}`, "", "launch_configuration name=lc-1"},
		{"TerminateInstanceInAutoScalingGroup", `{"instanceId":"i-1","shouldDecrementDesiredCapacity":true}`, "", "unnamed"},
		{"CompleteLifecycleAction", `{"autoScalingGroupName":"web"}`, "", "ignored"},
	})
}
