package service

import "testing"

func TestSchedulerModel(t *testing.T) {
	testModelled(t, scheduler, []modelled{
		{"CreateSchedule", `{"name":"nightly","groupName":"jobs","scheduleExpression":"rate(1 day)"}`,
			`{"scheduleArn":"arn:aws:scheduler:us-west-2:111122223333:schedule/jobs/nightly"}`, "scheduler_schedule group_name=jobs name=nightly"},
		// A call that leaves the group out is for the default one.
		{"UpdateSchedule", `{"name":"nightly","scheduleExpression":"rate(2 days)"}`, "", "scheduler_schedule group_name=default name=nightly"},
		{"DeleteSchedule", `{"name":"nightly","groupName":"jobs"}`, "", "scheduler_schedule group_name=jobs name=nightly"},
		// Deleting a group deletes its schedules.
		{"DeleteScheduleGroup", `{"name":"jobs"}`, "", "+scheduler_schedule group_name=jobs"},
		{"CreateScheduleGroup", `{"name":"jobs"}`, "", "not_mapped"},
		{"TagResource", `{"resourceArn":"arn:aws:scheduler:us-west-2:111122223333:schedule-group/jobs"}`, "", "not_mapped"},
	})
}
