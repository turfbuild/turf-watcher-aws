package service

import "testing"

// The calls of a capture that created, changed and destroyed one object of
// each kind, with the Terraform provider and by hand.
// Application Auto Scaling's are in a file of their own, since both APIs have
// a PutScalingPolicy and a DeleteScheduledAction.
func TestAutoScalingEvents(t *testing.T) {
	testEventFiles(t, autoscaling, map[string]map[string]string{"autoscaling": {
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
	}, "application-autoscaling": {
		"DeleteScalingPolicy":   "appautoscaling_policy name=example-read resource_id=table/example-aas scalable_dimension=dynamodb:table:ReadCapacityUnits service_namespace=dynamodb",
		"DeleteScheduledAction": "unnamed",
		"DeregisterScalableTarget": lines(
			"+appautoscaling_policy resource_id=table/example-aas scalable_dimension=dynamodb:table:ReadCapacityUnits service_namespace=dynamodb",
			"appautoscaling_target resource_id=table/example-aas scalable_dimension=dynamodb:table:ReadCapacityUnits service_namespace=dynamodb",
		),
		"PutScalingPolicy":       "appautoscaling_policy name=example-read resource_id=table/example-aas scalable_dimension=dynamodb:table:ReadCapacityUnits service_namespace=dynamodb",
		"PutScheduledAction":     "not_mapped",
		"RegisterScalableTarget": "appautoscaling_target resource_id=table/example-aas scalable_dimension=dynamodb:table:ReadCapacityUnits service_namespace=dynamodb",
	}})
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

// Application Auto Scaling's calls, which CloudTrail records as
// autoscaling.amazonaws.com.
func TestApplicationAutoScalingModel(t *testing.T) {
	const (
		target = "resource_id=table/orders scalable_dimension=dynamodb:table:ReadCapacityUnits service_namespace=dynamodb"
		named  = `"serviceNamespace":"dynamodb","resourceId":"table/orders","scalableDimension":"dynamodb:table:ReadCapacityUnits"`
	)
	testModelled(t, autoscaling, []modelled{
		// Recorded, as AWS's documentation has it.
		{"RegisterScalableTarget", `{"resourceId":"spot-fleet-request/sfr-73fbd2ce","serviceNamespace":"ec2","scalableDimension":"ec2:spot-fleet-request:TargetCapacity",
			"minCapacity":2,"maxCapacity":10}`, "",
			"appautoscaling_target resource_id=spot-fleet-request/sfr-73fbd2ce scalable_dimension=ec2:spot-fleet-request:TargetCapacity service_namespace=ec2"},
		// The rest after the model.
		{"RegisterScalableTarget", `{` + named + `,"minCapacity":1,"maxCapacity":5}`,
			`{"scalableTargetARN":"arn:aws:application-autoscaling:us-west-2:111122223333:scalable-target/0a1b"}`, "appautoscaling_target " + target},
		// Deregistering a target deletes its policies.
		{"DeregisterScalableTarget", `{` + named + `}`, "", lines("appautoscaling_target "+target, "+appautoscaling_policy "+target)},
		// A policy of either API by the same call.
		{"PutScalingPolicy", `{"policyName":"reads",` + named + `,"policyType":"TargetTrackingScaling"}`,
			`{"policyARN":"arn:aws:autoscaling:us-west-2:111122223333:scalingPolicy:0a1b:resource/dynamodb/table/orders:policyName/reads"}`,
			"appautoscaling_policy name=reads " + target},
		{"PutScalingPolicy", `{"autoScalingGroupName":"web","policyName":"scale-out"}`, "", "autoscaling_policy autoscaling_group_name=web name=scale-out"},
		{"DeleteScalingPolicy", `{"policyName":"reads",` + named + `}`, "", "appautoscaling_policy name=reads " + target},
		{"DeleteScheduledAction", `{"scheduledActionName":"night",` + named + `}`, "", "unnamed"},
		{"DeleteScheduledAction", `{"autoScalingGroupName":"web","scheduledActionName":"night"}`, "", "autoscaling_schedule autoscaling_group_name=web scheduled_action_name=night"},
		{"PutScheduledAction", `{"scheduledActionName":"night",` + named + `}`, "", "not_mapped"},
		{"TagResource", `{"resourceARN":"arn:aws:application-autoscaling:us-west-2:111122223333:scalable-target/0a1b","tags":{"a":"b"}}`, "", "not_mapped"},
	})
}
