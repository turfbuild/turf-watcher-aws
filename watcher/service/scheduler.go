package service

// EventBridge Scheduler names a schedule by its group and its name, and a call
// that leaves the group out means the one named default. Deleting a group
// deletes its schedules. A schedule that deletes itself once it has run
// does so without a call. Only groups are tagged, and they have no identity.
var scheduler = Service{
	Source: "scheduler.amazonaws.com",

	Rules: []Rule{
		{
			Type: "aws_scheduler_schedule",
			Identity: Fields{
				"group_name": {{"request.groupName", ""}},
				"name":       {{"request.name", ""}},
			},
			Defaults: map[string]string{"group_name": "default"},
			Calls:    []string{"CreateSchedule", "DeleteSchedule", "UpdateSchedule"},
			Seen:     []string{"CreateSchedule", "DeleteSchedule", "UpdateSchedule"},
		},
		{
			Type:     "aws_scheduler_schedule",
			Identity: Fields{"group_name": {{"request.name", ""}}},
			GoesWith: []string{"DeleteScheduleGroup"},
			Seen:     []string{"DeleteScheduleGroup"},
		},
	},

	NotMapped: map[string][]string{
		"aws_scheduler_schedule_group has no identity": {"CreateScheduleGroup", "TagResource", "UntagResource"},
	},
}
