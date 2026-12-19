package service

import "testing"

func TestSNSModel(t *testing.T) {
	const topic = "arn:aws:sns:us-west-2:111122223333:alerts"
	const subscription = topic + ":6b0e71bd-7e97-4d97-80ce-4a0994e55286"
	testModelled(t, sns, []modelled{
		{"CreateTopic", `{"name":"alerts"}`, `{"topicArn":"` + topic + `"}`, "sns_topic arn=" + topic},
		{"SetTopicAttributes", `{"topicArn":"` + topic + `","attributeName":"Policy"}`, "", lines(
			"sns_topic arn="+topic, "sns_topic_policy arn="+topic,
		)},
		{"AddPermission", `{"topicArn":"` + topic + `","label":"l"}`, "", lines("sns_topic arn="+topic, "sns_topic_policy arn="+topic)},
		{"PutDataProtectionPolicy", `{"resourceArn":"` + topic + `"}`, "", lines(
			"sns_topic arn="+topic, "sns_topic_data_protection_policy arn="+topic,
		)},
		{"DeleteTopic", `{"topicArn":"` + topic + `"}`, "", lines(
			"sns_topic arn="+topic, "sns_topic_data_protection_policy arn="+topic, "sns_topic_policy arn="+topic,
			"+sns_topic_subscription topic="+topic,
		)},
		{"Subscribe", `{"topicArn":"` + topic + `","protocol":"sqs"}`, `{"subscriptionArn":"` + subscription + `"}`,
			"sns_topic_subscription arn=" + subscription + " topic=" + topic},
		{"Subscribe", `{"topicArn":"` + topic + `","protocol":"email"}`, `{"subscriptionArn":"pending confirmation"}`, ""},
		{"Unsubscribe", `{"subscriptionArn":"` + subscription + `"}`, "", "sns_topic_subscription arn=" + subscription + " topic=" + topic},
		{"SetSubscriptionAttributes", `{"subscriptionArn":"` + subscription + `"}`, "", "sns_topic_subscription arn=" + subscription + " topic=" + topic},
		{"Publish", `{"topicArn":"` + topic + `"}`, "", "ignored"},
	})
}
