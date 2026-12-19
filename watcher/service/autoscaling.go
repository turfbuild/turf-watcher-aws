package service

// Auto Scaling names a group by its name, and what a group has by the group's
// name and its own. Deleting a group deletes its policies, hooks and
// scheduled actions. A policy is named by its name or its ARN, which has the
// group's. Scaling that the group does by itself is not a call.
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
			Type:     "aws_launch_configuration",
			Identity: Fields{"name": {{"request.launchConfigurationName", ""}}},
			Calls:    []string{"CreateLaunchConfiguration", "DeleteLaunchConfiguration"},
		},
	},
	Unnamed: map[string][]Form{
		"TerminateInstanceInAutoScalingGroup": {{At: "request.instanceId", Why: "it names an instance and not its group"}},
	},

	NotMapped: map[string][]string{
		"aws_autoscaling_notification has no identity":    {"DeleteNotificationConfiguration", "PutNotificationConfiguration"},
		"no resource type manages the account's settings": {"PutAccountSetting"},
	},
	Ignored: map[string][]string{
		"it is about one instance's lifecycle or health, and configures nothing": {
			"CompleteLifecycleAction", "RecordLifecycleActionHeartbeat", "SetInstanceHealth",
		},
	},
}
