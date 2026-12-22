package service

// CloudTrail takes a trail by its name or its ARN, trail/name, and an event
// data store by its ARN, eventdatastore/id, or that ID alone. Their identities
// have the ARN, and are compared by the name or the ID in it. A trail's calls
// are made in its home region, which its ARN has. The tag calls take channels
// and dashboards too, which no resource type with an identity manages.
var cloudtrail = Service{
	Source: "cloudtrail.amazonaws.com",

	Rules: []Rule{
		{
			Type:     "aws_cloudtrail",
			Identity: Fields{"arn": {{"request.name", CloudTrailTrail}}},
			Calls:    []string{"CreateTrail", "DeleteTrail", "StartLogging", "StopLogging", "UpdateTrail"},
			Seen:     []string{"CreateTrail", "DeleteTrail", "StartLogging", "StopLogging", "UpdateTrail"},
		},
		{
			Type:     "aws_cloudtrail",
			Identity: Fields{"arn": {{"request.trailName", CloudTrailTrail}}},
			Calls:    []string{"PutEventConfiguration", "PutEventSelectors", "PutInsightSelectors"},
			Seen:     []string{"PutEventSelectors"},
		},
		{
			Type:     "aws_cloudtrail",
			Identity: Fields{"arn": {{"request.resourceId", CloudTrailTrailOfARN}}},
			Calls:    []string{"AddTags", "RemoveTags"},
			Seen:     []string{"AddTags", "RemoveTags"},
		},
		{
			Type:     "aws_cloudtrail_event_data_store",
			Identity: Fields{"arn": {{"response.eventDataStoreArn", CloudTrailEventDataStore}}},
			Calls:    []string{"CreateEventDataStore"},
		},
		{
			Type:     "aws_cloudtrail_event_data_store",
			Identity: Fields{"arn": {{"request.eventDataStore", CloudTrailEventDataStore}}},
			Calls: []string{
				"DeleteEventDataStore", "DisableFederation", "EnableFederation", "PutEventConfiguration", "PutInsightSelectors",
				"RestoreEventDataStore", "StartEventDataStoreIngestion", "StopEventDataStoreIngestion", "UpdateEventDataStore",
			},
		},
		{
			Type:     "aws_cloudtrail_event_data_store",
			Identity: Fields{"arn": {{"request.resourceId", CloudTrailEventDataStoreOfARN}}},
			Calls:    []string{"AddTags", "RemoveTags"},
		},
	},
	Identities: map[string]Fields{
		"aws_cloudtrail":                  {"arn": {{"arn", CloudTrailTrailOfARN}}},
		"aws_cloudtrail_event_data_store": {"arn": {{"arn", CloudTrailEventDataStoreOfARN}}},
	},
	Unnamed: map[string][]Form{
		"AddTags":    cloudtrailTagged,
		"RemoveTags": cloudtrailTagged,
	},

	NotMapped: map[string][]string{
		"aws_cloudtrail_organization_delegated_admin_account has no identity": {
			"DeregisterOrganizationDelegatedAdmin", "RegisterOrganizationDelegatedAdmin",
		},
		"no resource type manages a channel, a dashboard or a resource policy": {
			"CreateChannel", "CreateDashboard", "CreateServiceLinkedChannel", "DeleteChannel", "DeleteDashboard",
			"DeleteResourcePolicy", "DeleteServiceLinkedChannel", "PutResourcePolicy", "UpdateChannel", "UpdateDashboard",
			"UpdateServiceLinkedChannel",
		},
	},
	Ignored: map[string][]string{
		"it runs a query, an import or a dashboard's refresh, and configures nothing": {
			"CancelQuery", "GenerateQuery", "StartDashboardRefresh", "StartImport", "StartQuery", "StopImport",
		},
	},
}

// cloudtrailTagged are the objects that the tag calls take and that no rule
// reads.
var cloudtrailTagged = kinds("request.resourceId", "no resource type manages a channel or a dashboard", "channel/", "dashboard/")
