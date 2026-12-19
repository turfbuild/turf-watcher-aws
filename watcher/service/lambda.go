package service

import "slices"

// Lambda takes a function in several forms (FunctionName), and an identity may
// hold the one that the configuration has: the provider keeps an alias's
// function_name as it was written.
var lambda = Service{
	Source:     "lambda.amazonaws.com",
	DatedNames: true,

	Rules: []Rule{
		{
			Type:     "aws_lambda_function",
			Identity: Fields{"function_name": {{"request.functionName", FunctionName}}},
			Calls: []string{
				"CreateFunction", "DeleteFunction", "DeleteFunctionCodeSigningConfig", "DeleteFunctionConcurrency", "PublishVersion",
				"PutFunctionCodeSigningConfig", "PutFunctionConcurrency", "UpdateFunctionCode", "UpdateFunctionConfiguration",
			},
			Seen: []string{"CreateFunction", "DeleteFunction", "UpdateFunctionCode", "UpdateFunctionConfiguration"},
		},
		{
			Type:     "aws_lambda_function",
			Identity: Fields{"function_name": {{"request.resource", FunctionNameOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type: "aws_lambda_permission",
			Identity: Fields{
				"function_name": {{"request.functionName", FunctionName}},
				"statement_id":  {{"request.statementId", ""}},
				"qualifier":     {{"request.qualifier", ""}, {"request.functionName", FunctionQualifier}},
			},
			Optional: []string{"qualifier"},
			Calls:    []string{"AddPermission", "RemovePermission"},
			Seen:     []string{"AddPermission", "RemovePermission"},
		},
		{
			// A function takes all of its permissions along, and a version or an
			// alias those on it.
			Type: "aws_lambda_permission",
			Identity: Fields{
				"function_name": {{"request.functionName", FunctionName}},
				"qualifier":     {{"request.qualifier", ""}, {"request.functionName", FunctionQualifier}},
			},
			GoesWith: []string{"DeleteFunction"},
			Seen:     []string{"DeleteFunction"},
		},
		{
			// Both replace the whole policy that permissions are statements of.
			Type: "aws_lambda_permission",
			Identity: Fields{
				"function_name": {{"request.resourceArn", FunctionName}},
				"qualifier":     {{"request.resourceArn", FunctionQualifier}},
			},
			GoesWith: []string{"DeleteResourcePolicy", "PutResourcePolicy"},
		},
		{
			Type: "aws_lambda_resource_policy",
			Identity: Fields{
				"function_name": {{"request.resourceArn", FunctionName}},
				"qualifier":     {{"request.resourceArn", FunctionQualifier}},
			},
			Optional: []string{"qualifier"},
			Calls:    []string{"DeleteResourcePolicy", "PutResourcePolicy"},
		},
		{
			// A permission is a statement in the same policy.
			Type: "aws_lambda_resource_policy",
			Identity: Fields{
				"function_name": {{"request.functionName", FunctionName}},
				"qualifier":     {{"request.qualifier", ""}, {"request.functionName", FunctionQualifier}},
			},
			Optional: []string{"qualifier"},
			Calls:    []string{"AddPermission", "RemovePermission"},
			GoesWith: []string{"DeleteFunction"},
			Seen:     []string{"AddPermission", "DeleteFunction", "RemovePermission"},
		},
		{
			Type: "aws_lambda_alias",
			Identity: Fields{
				"function_name": {{"request.functionName", FunctionName}},
				"name":          {{"request.name", ""}},
			},
			Calls: []string{"CreateAlias", "DeleteAlias", "UpdateAlias"},
		},
		{
			// With a qualifier, it deletes one version and no alias.
			Type:     "aws_lambda_alias",
			Identity: Fields{"function_name": {{"request.functionName", FunctionName}}},
			Unless:   []From{{"request.qualifier", ""}, {"request.functionName", FunctionQualifier}},
			GoesWith: []string{"DeleteFunction"},
			Seen:     []string{"DeleteFunction"},
		},
		{
			Type: "aws_lambda_function_scaling_config",
			Identity: Fields{
				"function_name": {{"request.functionName", FunctionName}},
				"qualifier":     {{"request.qualifier", ""}, {"request.functionName", FunctionQualifier}},
			},
			Calls:    []string{"PutFunctionScalingConfig"},
			GoesWith: []string{"DeleteFunction"},
			Seen:     []string{"DeleteFunction"},
		},
		{
			Type:     "aws_lambda_event_source_mapping",
			Identity: Fields{"uuid": {{"response.uuid", ""}}},
			Calls:    []string{"CreateEventSourceMapping"},
		},
		{
			Type:     "aws_lambda_event_source_mapping",
			Identity: Fields{"uuid": {{"request.uuid", ""}}},
			Calls:    []string{"DeleteEventSourceMapping", "UpdateEventSourceMapping"},
		},
		{
			Type:     "aws_lambda_event_source_mapping",
			Identity: Fields{"uuid": {{"request.resource", EventSourceMappingOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type: "aws_lambda_layer_version",
			Identity: Fields{
				"layer_name": {{"request.layerName", LayerName}},
				"version":    {{"response.version", ""}},
			},
			Calls: []string{"PublishLayerVersion"},
		},
		{
			Type: "aws_lambda_layer_version",
			Identity: Fields{
				"layer_name": {{"request.layerName", LayerName}},
				"version":    {{"request.versionNumber", ""}},
			},
			Calls: []string{"DeleteLayerVersion"},
		},
		{
			Type:     "aws_lambda_capacity_provider",
			Identity: Fields{"name": {{"request.capacityProviderName", CapacityProvider}}},
			Calls:    []string{"CreateCapacityProvider", "DeleteCapacityProvider", "UpdateCapacityProvider"},
		},
		{
			Type:     "aws_lambda_capacity_provider",
			Identity: Fields{"name": {{"request.resource", CapacityProviderOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
	},

	Identities: map[string]Fields{
		"aws_lambda_alias": {
			"function_name": {{"function_name", FunctionName}},
			"name":          {{"name", ""}},
		},
		"aws_lambda_function_scaling_config": {
			"function_name": {{"function_name", FunctionName}},
			"qualifier":     {{"qualifier", ""}},
		},
		"aws_lambda_layer_version": {
			"layer_name": {{"layer_name", LayerName}},
			"version":    {{"version", ""}},
		},
		"aws_lambda_permission": {
			"function_name": {{"function_name", FunctionName}},
			"statement_id":  {{"statement_id", ""}},
			"qualifier":     {{"qualifier", ""}, {"function_name", FunctionQualifier}},
		},
		"aws_lambda_resource_policy": {
			"function_name": {{"resource_arn", FunctionName}},
			"qualifier":     {{"resource_arn", FunctionQualifier}},
		},
	},

	// The first two kinds are newer than any event that the rules were checked
	// against, and their calls are in this service's reference.
	Without: map[string]string{
		"aws_lambdacore_network_connector": "Lambda's network connectors are not mapped yet",
		"aws_lambdamicrovms_image":         "Lambda's MicroVMs are not mapped yet",
		"aws_lambdamicrovms_microvm":       "Lambda's MicroVMs are not mapped yet",
		"aws_lambdaweb_function":           "Lambda's web functions are not mapped yet",
		"aws_lambdaweb_function_endpoint":  "Lambda's web functions are not mapped yet",
		"aws_lambdaweb_function_revision":  "Lambda's web functions are not mapped yet",
		"aws_lambdaweb_resource_policy":    "Lambda's web functions are not mapped yet",
	},
	Unnamed: map[string][]Form{
		"TagResource":   lambdaTagged,
		"UntagResource": lambdaTagged,
	},

	NotMapped: map[string][]string{
		"aws_lambda_function_url has no identity": {"CreateFunctionUrlConfig", "DeleteFunctionUrlConfig", "UpdateFunctionUrlConfig"},
		"aws_lambda_function_event_invoke_config has no identity": {
			"DeleteFunctionEventInvokeConfig", "PutFunctionEventInvokeConfig", "UpdateFunctionEventInvokeConfig",
		},
		"aws_lambda_provisioned_concurrency_config has no identity": {"DeleteProvisionedConcurrencyConfig", "PutProvisionedConcurrencyConfig"},
		"aws_lambda_function_recursion_config has no identity":      {"PutFunctionRecursionConfig"},
		"aws_lambda_runtime_management_config has no identity":      {"PutRuntimeManagementConfig"},
		"aws_lambda_layer_version_permission has no identity":       {"AddLayerVersionPermission", "RemoveLayerVersionPermission"},
		"aws_lambda_code_signing_config has no identity":            {"CreateCodeSigningConfig", "DeleteCodeSigningConfig", "UpdateCodeSigningConfig"},
		"network connectors are not mapped yet":                     {"CreateNetworkConnector", "DeleteNetworkConnector", "UpdateNetworkConnector"},
		"MicroVMs are not mapped yet": {
			"CreateMicrovmImage", "DeleteMicrovmImage", "DeleteMicrovmImageVersion", "ResumeMicrovm", "RunMicrovm", "SuspendMicrovm",
			"TerminateMicrovm", "UpdateMicrovmImage", "UpdateMicrovmImageVersion",
		},
		"web functions are not mapped yet": {
			"CreateWebFunction", "CreateWebFunctionEndpoint", "CreateWebFunctionRevision", "DeleteWebFunction", "DeleteWebFunctionEndpoint",
			"DeleteWebFunctionRevision", "UpdateWebFunctionEndpoint",
		},
		"no resource type manages a layer apart from its versions": {"CreateLayer", "DeleteLayer", "UpdateLayer"},
		"no resource type manages a runtime": {
			"CreateRuntime", "CreateRuntimeAlias", "CreateRuntimeVersion", "DeleteRuntime",
			"DeleteRuntimeAlias", "DeleteRuntimeVersion", "RestoreRuntime", "UpdateRuntime", "UpdateRuntimeAlias", "UpdateRuntimeVersion",
		},
	},
	Ignored: map[string][]string{
		"it runs code and configures nothing": {
			"CancelDurableExecutionJob", "CheckpointDurableExecution", "ConnectMicrovm", "CreateMicrovmAuthToken", "CreateMicrovmShellAuthToken", "DeleteDurableExecution",
			"Invoke", "InvokeAsync", "InvokeFunctionUrl", "InvokeWebFunctionEndpoint", "InvokeWithResponseStream", "PauseDurableExecution",
			"ResumeDurableExecution", "SendDurableExecutionCallbackFailure", "SendDurableExecutionCallbackHeartbeat",
			"SendDurableExecutionCallbackSuccess", "StopDurableExecution", "StopDurableExecutionsByFunction",
		},
		"it is a permission and not a call": {
			"DisableReplication", "EnableReplication", "UpdateFunctionCodeSigningConfig",
		},
	},
}

// lambdaTagged are the kinds of ARN that the tag calls take and no rule reads.
var lambdaTagged = slices.Concat(
	kinds("request.resource", "aws_lambda_code_signing_config has no identity", "code-signing-config:*"),
	kinds("request.resource", "Lambda's network connectors are not mapped yet", "network-connector:*"),
)
