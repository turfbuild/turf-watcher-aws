package service

import "testing"

func TestEventBridgeModel(t *testing.T) {
	const arn = "arn:aws:events:us-west-2:111122223333:"
	testModelled(t, events, []modelled{
		{"CreateEventBus", `{"name":"orders"}`, "", "cloudwatch_event_bus name=orders"},
		{"TagResource", `{"resourceARN":"` + arn + `event-bus/orders"}`, "", "cloudwatch_event_bus name=orders"},
		{"DeleteEventBus", `{"name":"orders"}`, "", lines(
			"cloudwatch_event_bus name=orders", "cloudwatch_event_bus_policy event_bus_name=orders",
		)},
		// A call that leaves out the bus is for the default one.
		{"PutPermission", `{"action":"events:PutEvents","principal":"444455556666","statementId":"s1"}`, "", lines(
			"cloudwatch_event_bus_policy event_bus_name=default", "cloudwatch_event_permission statement_id=s1",
		)},
		{"PutPermission", `{"eventBusName":"` + arn + `event-bus/orders","policy":"{}"}`, "", "cloudwatch_event_bus_policy event_bus_name=orders"},
		{"RemovePermission", `{"eventBusName":"orders","statementId":"s1"}`, "", lines(
			"cloudwatch_event_bus_policy event_bus_name=orders", "cloudwatch_event_permission statement_id=s1",
		)},
		// A rule is named without its bus.
		{"PutRule", `{"name":"nightly","eventBusName":"orders"}`, `{"ruleArn":"` + arn + `rule/orders/nightly"}`, "cloudwatch_event_rule name=nightly"},
		{"DisableRule", `{"name":"nightly"}`, "", "cloudwatch_event_rule name=nightly"},
		{"TagResource", `{"resourceARN":"` + arn + `rule/nightly"}`, "", "cloudwatch_event_rule name=nightly"},
		{"UntagResource", `{"resourceARN":"` + arn + `rule/orders/nightly"}`, "", "cloudwatch_event_rule name=nightly"},
		{"PutTargets", `{"rule":"nightly","targets":[{"id":"a","arn":"arn:aws:lambda:us-west-2:111122223333:function:f"},{"id":"b"}]}`, "", lines(
			"cloudwatch_event_target event_bus_name=default rule=nightly target_id=a",
			"cloudwatch_event_target event_bus_name=default rule=nightly target_id=b",
		)},
		{"RemoveTargets", `{"rule":"nightly","eventBusName":"` + arn + `event-bus/orders","ids":["a"]}`, "",
			"cloudwatch_event_target event_bus_name=orders rule=nightly target_id=a"},
		{"UpdateConnection", `{"name":"partner"}`, "", "cloudwatch_event_connection name=partner"},
		{"UpdateArchive", `{"archiveName":"all"}`, "", "cloudwatch_event_archive name=all"},
		{"PutEvents", `{"entries":[]}`, "", "ignored"},
	})
}

// A target's identity holds its bus as the configuration gives it, by name
// or by ARN.
func TestEventBridgeIdentity(t *testing.T) {
	got := Default.Identity("aws_cloudwatch_event_target", map[string]any{
		"event_bus_name": "arn:aws:events:us-west-2:111122223333:event-bus/orders", "rule": "nightly", "target_id": "a",
	})
	if got["event_bus_name"] != "orders" || got["rule"] != "nightly" || got["target_id"] != "a" {
		t.Errorf("%v", got)
	}
}
