package service

// Auto Scaling names a group by its name, and what a group has by the group's
// name and its own. Deleting a group deletes its policies, hooks and
// scheduled actions. A policy is named by its name or its ARN, which has the
// group's. Scaling that the group does by itself is not a call.
//
// CloudTrail records Application Auto Scaling's calls under this source too,
// with application-autoscaling in their additionalEventData. Its calls name a
// scalable target by its service namespace, resource ID and dimension, which
// EC2 Auto Scaling's never have, and its PutScalingPolicy and
// DeleteScheduledAction have the names of EC2 Auto Scaling's: each API's
// rules read only what its own calls have. Deregistering a scalable target
// deletes its policies.
var autoscaling = Service{
	Source: "autoscaling.amazonaws.com",

	Rules: []Rule{
		{
			Type:     "aws_autoscaling_group",
			Identity: Fields{"name": {{"request.autoScalingGroupName", ""}}},
			Calls: []string{
				"AttachInstances", "AttachLoadBalancerTargetGroups", "AttachLoadBalancers", "AttachTrafficSources",
				"CancelInstanceRefresh", "CreateAutoScalingGroup", "DeleteAutoScalingGroup", "DeleteWarmPool", "DetachInstances",
				"DetachLoadBalancerTargetGroups", "DetachLoadBalancers", "DetachTrafficSources", "DisableMetricsCollection",
				"EnableMetricsCollection", "EnterStandby", "ExecutePolicy", "ExitStandby", "LaunchInstances", "PutWarmPool",
				"ResumeProcesses", "RollbackInstanceRefresh", "SetDesiredCapacity", "SetInstanceProtection",
				"StartInstanceRefresh", "SuspendProcesses", "TerminateInstanceInAutoScalingGroup", "UpdateAutoScalingGroup",
			},
			Seen: []string{"CreateAutoScalingGroup", "DeleteAutoScalingGroup", "UpdateAutoScalingGroup"},
		},
		{
			Type:     "aws_autoscaling_group",
			Identity: Fields{"name": {{"request.tags[].resourceId", ""}}},
			Calls:    []string{"CreateOrUpdateTags", "DeleteTags"},
			Seen:     []string{"CreateOrUpdateTags", "DeleteTags"},
		},
		{
			Type: "aws_autoscaling_lifecycle_hook",
			Identity: Fields{
				"autoscaling_group_name": {{"request.autoScalingGroupName", ""}},
				"name":                   {{"request.lifecycleHookName", ""}},
			},
			Calls: []string{"DeleteLifecycleHook", "PutLifecycleHook"},
			Seen:  []string{"DeleteLifecycleHook", "PutLifecycleHook"},
		},
		{
			Type:     "aws_autoscaling_lifecycle_hook",
			Identity: Fields{"autoscaling_group_name": {{"request.autoScalingGroupName", ""}}},
			GoesWith: []string{"DeleteAutoScalingGroup"},
			Seen:     []string{"DeleteAutoScalingGroup"},
		},
		{
			Type: "aws_autoscaling_policy",
			Identity: Fields{
				"autoscaling_group_name": {{"request.autoScalingGroupName", ""}, {"request.policyName", ScalingPolicyGroupOfARN}},
				"name":                   {{"request.policyName", ScalingPolicy}},
			},
			Calls: []string{"DeletePolicy", "PutScalingPolicy"},
			Seen:  []string{"DeletePolicy", "PutScalingPolicy"},
		},
		{
			Type:     "aws_autoscaling_policy",
			Identity: Fields{"autoscaling_group_name": {{"request.autoScalingGroupName", ""}}},
			GoesWith: []string{"DeleteAutoScalingGroup"},
			Seen:     []string{"DeleteAutoScalingGroup"},
		},
		{
			Type: "aws_autoscaling_schedule",
			Identity: Fields{
				"autoscaling_group_name": {{"request.autoScalingGroupName", ""}},
				"scheduled_action_name":  {{"request.scheduledActionName", ""}},
			},
			Calls: []string{"DeleteScheduledAction", "PutScheduledUpdateGroupAction"},
			Seen:  []string{"DeleteScheduledAction", "PutScheduledUpdateGroupAction"},
		},
		{
			Type: "aws_autoscaling_schedule",
			Identity: Fields{
				"autoscaling_group_name": {{"request.autoScalingGroupName", ""}},
				"scheduled_action_name":  {{"request.scheduledUpdateGroupActions[].scheduledActionName", ""}, {"request.scheduledActionNames[]", ""}},
			},
			Calls: []string{"BatchDeleteScheduledAction", "BatchPutScheduledUpdateGroupAction"},
		},
		{
			Type:     "aws_autoscaling_schedule",
			Identity: Fields{"autoscaling_group_name": {{"request.autoScalingGroupName", ""}}},
			GoesWith: []string{"DeleteAutoScalingGroup"},
			Seen:     []string{"DeleteAutoScalingGroup"},
		},
		{
			Type: "aws_appautoscaling_policy",
			Identity: Fields{
				"name":               {{"request.policyName", ""}},
				"resource_id":        {{"request.resourceId", ""}},
				"scalable_dimension": {{"request.scalableDimension", ""}},
				"service_namespace":  {{"request.serviceNamespace", ""}},
			},
			Calls: []string{"DeleteScalingPolicy", "PutScalingPolicy"},
			Seen:  []string{"DeleteScalingPolicy", "PutScalingPolicy"},
		},
		{
			Type: "aws_appautoscaling_policy",
			Identity: Fields{
				"resource_id":        {{"request.resourceId", ""}},
				"scalable_dimension": {{"request.scalableDimension", ""}},
				"service_namespace":  {{"request.serviceNamespace", ""}},
			},
			GoesWith: []string{"DeregisterScalableTarget"},
			Seen:     []string{"DeregisterScalableTarget"},
		},
		{
			Type: "aws_appautoscaling_target",
			Identity: Fields{
				"resource_id":        {{"request.resourceId", ""}},
				"scalable_dimension": {{"request.scalableDimension", ""}},
				"service_namespace":  {{"request.serviceNamespace", ""}},
			},
			Calls: []string{"DeregisterScalableTarget", "RegisterScalableTarget"},
			Seen:  []string{"DeregisterScalableTarget", "RegisterScalableTarget"},
		},
		{
			Type:     "aws_launch_configuration",
			Identity: Fields{"name": {{"request.launchConfigurationName", ""}}},
			Calls:    []string{"CreateLaunchConfiguration", "DeleteLaunchConfiguration"},
		},
	},
	Unnamed: map[string][]Form{
		"TerminateInstanceInAutoScalingGroup": {{At: "request.instanceId", Why: "it names an instance and not its group"}},
		"DeleteScheduledAction": {{
			At: "request.serviceNamespace", Why: "it is Application Auto Scaling's, and aws_appautoscaling_scheduled_action has no identity",
		}},
	},

	NotMapped: map[string][]string{
		"aws_autoscaling_notification has no identity":                                          {"DeleteNotificationConfiguration", "PutNotificationConfiguration"},
		"no resource type manages the account's settings":                                       {"PutAccountSetting"},
		"aws_appautoscaling_scheduled_action has no identity":                                   {"PutScheduledAction"},
		"a scalable target is tagged by its ARN, which has an ID and not the target's identity": {"TagResource", "UntagResource"},
	},
	Ignored: map[string][]string{
		"it is about one instance's lifecycle or health, and configures nothing": {
			"CompleteLifecycleAction", "RecordLifecycleActionHeartbeat", "SetInstanceHealth",
		},
	},
}
