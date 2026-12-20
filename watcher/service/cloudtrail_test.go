package service

import "testing"

// The calls of a capture that created, changed and destroyed one object of
// each kind, with the Terraform provider and by hand.
func TestCloudTrailEvents(t *testing.T) {
	testEvents(t, cloudtrail, map[string]string{
		"AddTags":                     "cloudtrail arn=example-trail",
		"CreateEventDataStore failed": "unnamed",
		"CreateTrail":                 "cloudtrail arn=example-trail",
		"DeleteTrail":                 "cloudtrail arn=example-trail",
		"PutEventSelectors":           "cloudtrail arn=example-trail",
		"RemoveTags":                  "cloudtrail arn=example-trail",
		"StartLogging":                "cloudtrail arn=example-trail",
		"StopLogging":                 "cloudtrail arn=example-trail",
		"UpdateTrail":                 "cloudtrail arn=example-trail",
	})
}

func TestCloudTrailModel(t *testing.T) {
	const (
		arn   = "arn:aws:cloudtrail:us-west-2:111122223333:"
		trail = arn + "trail/audit"
		store = arn + "eventdatastore/0b1c2d3e-4f50-6172-8394-a5b6c7d8e9f0"
		id    = "0b1c2d3e-4f50-6172-8394-a5b6c7d8e9f0"
	)
	testModelled(t, cloudtrail, []modelled{
		{"CreateTrail", `{"name":"audit","s3BucketName":"logs"}`, `{"name":"audit","trailARN":"` + trail + `"}`, "cloudtrail arn=audit"},
		// A trail is named by its name or its ARN.
		{"UpdateTrail", `{"name":"` + trail + `","enableLogFileValidation":true}`, "", "cloudtrail arn=audit"},
		{"StopLogging", `{"name":"audit"}`, "", "cloudtrail arn=audit"},
		{"PutEventSelectors", `{"trailName":"audit","advancedEventSelectors":[]}`, "", "cloudtrail arn=audit"},
		{"PutInsightSelectors", `{"trailName":"` + trail + `","insightSelectors":[]}`, "", "cloudtrail arn=audit"},
		// Insights on an event data store, which the provider does not manage:
		// the source store is named, and not where its insights go.
		{"PutInsightSelectors", `{"eventDataStore":"` + id + `","insightsDestination":"e-2","insightSelectors":[]}`, "", "cloudtrail_event_data_store arn=" + id},
		{"DeleteTrail", `{"name":"` + store + `"}`, "", "unnamed"},
		{"AddTags", `{"resourceId":"` + trail + `","tagsList":[{"key":"a","value":"b"}]}`, "", "cloudtrail arn=audit"},
		// An event data store is named by its ARN or its ID.
		{"CreateEventDataStore", `{"name":"lake"}`, `{"eventDataStoreArn":"` + store + `","name":"lake"}`, "cloudtrail_event_data_store arn=" + id},
		{"UpdateEventDataStore", `{"eventDataStore":"` + store + `","retentionPeriod":90}`, "", "cloudtrail_event_data_store arn=" + id},
		{"StopEventDataStoreIngestion", `{"eventDataStore":"` + id + `"}`, "", "cloudtrail_event_data_store arn=" + id},
		{"RestoreEventDataStore", `{"eventDataStore":"` + id + `"}`, "", "cloudtrail_event_data_store arn=" + id},
		{"EnableFederation", `{"eventDataStore":"` + store + `","federationRoleArn":"arn:aws:iam::111122223333:role/f"}`, "", "cloudtrail_event_data_store arn=" + id},
		{"PutEventConfiguration", `{"eventDataStore":"` + id + `","maxEventSize":"Large"}`, "", "cloudtrail_event_data_store arn=" + id},
		{"PutEventConfiguration", `{"trailName":"audit","maxEventSize":"Large"}`, "", "cloudtrail arn=audit"},
		{"RemoveTags", `{"resourceId":"` + store + `","tagsList":[{"key":"a"}]}`, "", "cloudtrail_event_data_store arn=" + id},
		{"AddTags", `{"resourceId":"` + arn + `channel/c-1"}`, "", "unnamed"},
		{"PutResourcePolicy", `{"resourceArn":"` + store + `","resourcePolicy":"{}"}`, "", "not_mapped"},
		{"StartQuery", `{"queryStatement":"SELECT 1"}`, "", "ignored"},
	})
}

// An identity has the ARN, and is compared by the name or the ID in it.
func TestCloudTrailIdentity(t *testing.T) {
	if got := Default.Identity("aws_cloudtrail", map[string]any{"arn": "arn:aws:cloudtrail:us-west-2:111122223333:trail/audit"}); got["arn"] != "audit" {
		t.Errorf("%v", got)
	}
	if got := Default.Identity("aws_cloudtrail_event_data_store", map[string]any{"arn": "arn:aws:cloudtrail:us-west-2:111122223333:eventdatastore/e-1"}); got["arn"] != "e-1" {
		t.Errorf("%v", got)
	}
}
