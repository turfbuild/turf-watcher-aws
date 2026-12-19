package service

// SNS names a topic and a subscription by its ARN, and a subscription's ARN is
// its topic's with an ID after it. The topic's policy and its data protection
// policy have the topic's ARN as their identity. A subscription is compared
// by its ARN and its topic's, so that deleting a topic takes its
// subscriptions along.
var sns = Service{
	Source: "sns.amazonaws.com",

	Rules: []Rule{
		{
			Type:     "aws_sns_topic",
			Identity: Fields{"arn": {{"response.topicArn", ""}}},
			Calls:    []string{"CreateTopic"},
			Seen:     []string{"CreateTopic"},
		},
		{
			Type:     "aws_sns_topic",
			Identity: Fields{"arn": {{"request.topicArn", ""}}},
			Calls:    []string{"AddPermission", "DeleteTopic", "RemovePermission", "SetTopicAttributes"},
			Seen:     []string{"DeleteTopic", "SetTopicAttributes"},
		},
		{
			Type:     "aws_sns_topic",
			Identity: Fields{"arn": {{"request.resourceArn", ""}}},
			Calls:    []string{"PutDataProtectionPolicy", "TagResource", "UntagResource"},
			Seen:     []string{"TagResource", "UntagResource"},
		},
		{
			// The policy is an attribute of the topic, and a permission is a
			// statement in it.
			Type:     "aws_sns_topic_policy",
			Identity: Fields{"arn": {{"request.topicArn", ""}}},
			Calls:    []string{"AddPermission", "DeleteTopic", "RemovePermission", "SetTopicAttributes"},
			Seen:     []string{"DeleteTopic", "SetTopicAttributes"},
		},
		{
			Type:     "aws_sns_topic_data_protection_policy",
			Identity: Fields{"arn": {{"request.resourceArn", ""}}},
			Calls:    []string{"PutDataProtectionPolicy"},
		},
		{
			Type:     "aws_sns_topic_data_protection_policy",
			Identity: Fields{"arn": {{"request.topicArn", ""}}},
			Calls:    []string{"DeleteTopic"},
			Seen:     []string{"DeleteTopic"},
		},
		{
			// A subscription that waits for its confirmation has no ARN yet.
			Type: "aws_sns_topic_subscription",
			Identity: Fields{
				"arn":   {{"response.subscriptionArn", ""}},
				"topic": {{"response.subscriptionArn", SubscriptionTopic}},
			},
			Calls: []string{"ConfirmSubscription", "Subscribe"},
			Seen:  []string{"Subscribe"},
		},
		{
			Type: "aws_sns_topic_subscription",
			Identity: Fields{
				"arn":   {{"request.subscriptionArn", ""}},
				"topic": {{"request.subscriptionArn", SubscriptionTopic}},
			},
			Calls: []string{"SetSubscriptionAttributes", "Unsubscribe"},
			Seen:  []string{"SetSubscriptionAttributes", "Unsubscribe"},
		},
		{
			Type:     "aws_sns_topic_subscription",
			Identity: Fields{"topic": {{"request.topicArn", ""}}},
			GoesWith: []string{"DeleteTopic"},
			Seen:     []string{"DeleteTopic"},
		},
	},
	Identities: map[string]Fields{
		"aws_sns_topic_subscription": {
			"arn":   {{"arn", ""}},
			"topic": {{"arn", SubscriptionTopic}},
		},
	},

	Unnamed: map[string][]Form{
		"Subscribe": {{At: "response.subscriptionArn", Value: "pending confirmation", Why: "a subscription that waits for confirmation has no ARN yet"}},
	},

	NotMapped: map[string][]string{
		"aws_sns_platform_application has no identity": {
			"CreatePlatformApplication", "DeletePlatformApplication", "SetPlatformApplicationAttributes",
		},
		"aws_sns_sms_preferences has no identity": {"SetSMSAttributes"},
		"no resource type manages a platform endpoint, or a phone number in the SMS sandbox": {
			"CreatePlatformEndpoint", "CreateSMSSandboxPhoneNumber", "DeleteEndpoint", "DeleteSMSSandboxPhoneNumber",
			"OptInPhoneNumber", "SetEndpointAttributes", "VerifySMSSandboxPhoneNumber",
		},
	},
	Ignored: map[string][]string{
		"it sends messages and configures nothing": {"Publish", "PublishBatch"},
	},
}
