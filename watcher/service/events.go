package service

// EventBridge takes a bus by its name or its ARN, and a call that leaves the
// bus out means the one named default. A rule's identity has its name and
// not its bus, so a call on a rule matches the rules of that name on every
// bus of the region. A permission's identity is its statement's ID alone.
var events = Service{
	Source: "events.amazonaws.com",
	// EventBridge writes the rule and the target that an archive keeps for
	// itself, Events-Archive-<name>, by calls that its API does not have.
	Internal: []string{"DeleteInternalRule", "PutInternalTargets", "RemoveInternalTargets"},

	Rules: []Rule{
		{
			Type:     "aws_cloudwatch_event_bus",
			Identity: Fields{"name": {{"request.name", ""}}},
			Calls:    []string{"CreateEventBus", "DeleteEventBus", "UpdateEventBus"},
			Seen:     []string{"CreateEventBus", "DeleteEventBus", "UpdateEventBus"},
		},
		{
			Type:     "aws_cloudwatch_event_bus",
			Identity: Fields{"name": {{"request.resourceARN", EventBusOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_cloudwatch_event_bus_policy",
			Identity: Fields{"event_bus_name": {{"request.eventBusName", EventBus}}},
			Defaults: map[string]string{"event_bus_name": "default"},
			Calls:    []string{"PutPermission", "RemovePermission"},
		},
		{
			Type:     "aws_cloudwatch_event_bus_policy",
			Identity: Fields{"event_bus_name": {{"request.name", ""}}},
			Calls:    []string{"DeleteEventBus"},
			Seen:     []string{"DeleteEventBus"},
		},
		{
			// A call with a whole policy and no statement names no permission.
			Type:     "aws_cloudwatch_event_permission",
			Identity: Fields{"statement_id": {{"request.statementId", ""}}},
			Calls:    []string{"PutPermission", "RemovePermission"},
		},
		{
			Type:     "aws_cloudwatch_event_rule",
			Identity: Fields{"name": {{"request.name", ""}}},
			Calls:    []string{"DeleteRule", "DisableRule", "EnableRule", "PutRule"},
			Seen:     []string{"DeleteRule", "DisableRule", "PutRule"},
		},
		{
			Type:     "aws_cloudwatch_event_rule",
			Identity: Fields{"name": {{"request.resourceARN", EventRuleOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"TagResource", "UntagResource"},
		},
		{
			Type: "aws_cloudwatch_event_target",
			Identity: Fields{
				"event_bus_name": {{"request.eventBusName", EventBus}},
				"rule":           {{"request.rule", ""}},
				"target_id":      {{"request.targets[].id", ""}},
			},
			Defaults: map[string]string{"event_bus_name": "default"},
			Calls:    []string{"PutTargets"},
			Seen:     []string{"PutTargets"},
		},
		{
			Type: "aws_cloudwatch_event_target",
			Identity: Fields{
				"event_bus_name": {{"request.eventBusName", EventBus}},
				"rule":           {{"request.rule", ""}},
				"target_id":      {{"request.ids[]", ""}},
			},
			Defaults: map[string]string{"event_bus_name": "default"},
			Calls:    []string{"RemoveTargets"},
			Seen:     []string{"RemoveTargets"},
		},
		{
			Type:     "aws_cloudwatch_event_api_destination",
			Identity: Fields{"name": {{"request.name", ""}}},
			Calls:    []string{"CreateApiDestination", "DeleteApiDestination", "UpdateApiDestination"},
			Seen:     []string{"CreateApiDestination", "DeleteApiDestination", "UpdateApiDestination"},
		},
		{
			Type:     "aws_cloudwatch_event_archive",
			Identity: Fields{"name": {{"request.archiveName", ""}}},
			Calls:    []string{"CreateArchive", "DeleteArchive", "UpdateArchive"},
			Seen:     []string{"CreateArchive", "DeleteArchive", "UpdateArchive"},
		},
		{
			Type:     "aws_cloudwatch_event_connection",
			Identity: Fields{"name": {{"request.name", ""}}},
			Calls:    []string{"CreateConnection", "DeauthorizeConnection", "DeleteConnection", "UpdateConnection"},
			Seen:     []string{"CreateConnection", "DeleteConnection", "UpdateConnection"},
		},
		{
			Type:     "aws_cloudwatch_event_endpoint",
			Identity: Fields{"name": {{"request.name", ""}}},
			Calls:    []string{"CreateEndpoint", "DeleteEndpoint", "UpdateEndpoint"},
		},
	},
	Identities: map[string]Fields{
		"aws_cloudwatch_event_bus_policy": {"event_bus_name": {{"event_bus_name", EventBus}}},
		"aws_cloudwatch_event_target": {
			"event_bus_name": {{"event_bus_name", EventBus}},
			"rule":           {{"rule", ""}},
			"target_id":      {{"target_id", ""}},
		},
	},

	Without: map[string]string{
		"aws_eventbridgev2_event_bus": "EventBridge's second API is not mapped yet: its model names no event source, its signing name is " +
			"events, and some of its calls have the names of this API's",
	},
	NotMapped: map[string][]string{
		"no resource type manages a partner's event source": {
			"ActivateEventSource", "CreatePartnerEventSource", "DeactivateEventSource", "DeletePartnerEventSource",
		},
		"it is a call of EventBridge's second API, which is not mapped yet": {
			"CreateEventSource", "CreateSubscriber", "DeleteEventSource", "DeleteResourcePolicy", "DeleteSubscriber",
			"PutResourcePolicy", "RevokeResource", "RotateWebhookCredentials", "UpdateEventSource", "UpdateSubscriber",
		},
	},
	Ignored: map[string][]string{
		"it sends, replays or delivers events and configures nothing": {
			"CancelReplay", "InvokeApiDestination", "PutEvents", "PutPartnerEvents", "PutRawEvents", "PutWebhookEvents",
			"StartReplay",
		},
		"it reads a connection's credentials": {"RetrieveConnectionCredentials"},
		"it is a permission and not a call":   {"AllowVendedLogDeliveryForResource"},
		"the service writes an archive's own rule, which no configuration holds": {
			"DeleteInternalRule", "PutInternalTargets", "RemoveInternalTargets",
		},
	},
}
