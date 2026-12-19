package service

import "testing"

func TestLambdaEvents(t *testing.T) {
	testEvents(t, lambda, map[string]string{
		"AddPermission20150331v2 failed": lines(
			"lambda_permission function_name=example-fleet-demo-0 statement_id=FunctionURLAllowPublicAccess",
			"lambda_resource_policy function_name=example-fleet-demo-0",
		),
		"AddPermission20150331v2": lines(
			"lambda_permission function_name=example-fleet-demo-1 statement_id=FunctionURLAllowPublicAccess",
			"lambda_resource_policy function_name=example-fleet-demo-1",
		),
		"CreateFunction20150331 failed": "lambda_function function_name=example-fleet-demo-1",
		"CreateFunction20150331":        "lambda_function function_name=example-fleet-demo-0",
		// A function's URL has no identity.
		"CreateFunctionUrlConfig": "not_mapped",
		"DeleteFunction20150331": lines(
			"+lambda_alias function_name=hello-1",
			"+lambda_function_scaling_config function_name=hello-1",
			"+lambda_permission function_name=hello-1",
			"+lambda_resource_policy function_name=hello-1",
			"lambda_function function_name=hello-1",
		),
		"DeleteFunctionUrlConfig": "not_mapped",
		"RemovePermission20150331v2": lines(
			"lambda_permission function_name=example-fleet-prod-1 statement_id=AllowPublicFunctionUrl",
			"lambda_resource_policy function_name=example-fleet-prod-1",
		),
		"UpdateFunctionCode20150331v2":                 "lambda_function function_name=hello-staging-0",
		"UpdateFunctionConfiguration20150331v2 failed": "lambda_function function_name=example-fleet-demo-3",
		"UpdateFunctionConfiguration20150331v2":        "lambda_function function_name=example-fleet-prod-1",
	})
}

func TestLambdaModel(t *testing.T) {
	testModelled(t, lambda, []modelled{
		{"DeleteFunction20150331", `{"functionName":"hello:3"}`, "", lines(
			"lambda_function function_name=hello", "+lambda_permission function_name=hello qualifier=3",
			"+lambda_resource_policy function_name=hello qualifier=3", "+lambda_function_scaling_config function_name=hello qualifier=3",
		)},
		{"AddPermission20150331v2", `{"functionName":"arn:aws:lambda:us-west-2:111122223333:function:hello","statementId":"s3","qualifier":"live"}`, "", lines(
			"lambda_permission function_name=hello qualifier=live statement_id=s3", "lambda_resource_policy function_name=hello qualifier=live",
		)},
		{"RemovePermission20150331v2", `{"functionName":"111122223333:function:hello:live","statementId":"s3"}`, "", lines(
			"lambda_permission function_name=hello qualifier=live statement_id=s3", "lambda_resource_policy function_name=hello qualifier=live",
		)},
		{"PutResourcePolicy", `{"resourceArn":"arn:aws:lambda:us-west-2:111122223333:function:hello:live"}`, "", lines(
			"+lambda_permission function_name=hello qualifier=live", "lambda_resource_policy function_name=hello qualifier=live",
		)},
		{"TagResource20170331v2", `{"resource":"arn:aws:lambda:us-west-2:111122223333:function:hello"}`, "", "lambda_function function_name=hello"},
		{"UntagResource20170331v2", `{"resource":"arn:aws:lambda:us-west-2:111122223333:event-source-mapping:u-1"}`, "", "lambda_event_source_mapping uuid=u-1"},
		{"TagResource", `{"resource":"arn:aws:lambda:us-west-2:111122223333:capacity-provider:big"}`, "", "lambda_capacity_provider name=big"},
		{"TagResource", `{"resource":"arn:aws:lambda:us-west-2:111122223333:code-signing-config:csc-1"}`, "", "unnamed"},
		{"PutFunctionConcurrency20171031", `{"functionName":"hello"}`, "", "lambda_function function_name=hello"},
		{"UpdateAlias20150331", `{"functionName":"hello","name":"live"}`, "", "lambda_alias function_name=hello name=live"},
		{"PutFunctionScalingConfig", `{"functionName":"hello","qualifier":"3"}`, "", "lambda_function_scaling_config function_name=hello qualifier=3"},
		{"CreateEventSourceMapping20150331", `{"functionName":"hello"}`, `{"uUID":"u-1"}`, "lambda_event_source_mapping uuid=u-1"},
		{"UpdateEventSourceMapping20150331", `{"uUID":"u-1"}`, "", "lambda_event_source_mapping uuid=u-1"},
		{"PublishLayerVersion20181031", `{"layerName":"deps"}`, `{"version":4}`, "lambda_layer_version layer_name=deps version=4"},
		{"DeleteLayerVersion20181031", `{"layerName":"arn:aws:lambda:us-west-2:111122223333:layer:deps","versionNumber":4}`, "", "lambda_layer_version layer_name=deps version=4"},
		{"UpdateCapacityProvider", `{"capacityProviderName":"arn:aws:lambda:us-west-2:111122223333:capacity-provider:big"}`, "", "lambda_capacity_provider name=big"},
		{"DeleteFunctionCodeSigningConfig", `null`, "", "unnamed"},
		{"NotACall", `{}`, "", "no_rule"},
	})
}
