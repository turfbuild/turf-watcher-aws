package service

import "slices"

// API Gateway records the calls of both its APIs as apigateway: REST APIs
// (aws_api_gateway_*) and HTTP and WebSocket APIs (aws_apigatewayv2_*). Some
// calls have one name in both, and name a REST API's objects by restApiId and
// the others' by apiId, so a call names one kind or the other. A call of one
// name whose other form is for a type without an identity is in Unnamed. A
// REST API's objects go with it when it is deleted or imported over, a
// resource's methods and integrations with the resource, and a method's
// responses and integration with the method.
var apigateway = Service{
	Source: "apigateway.amazonaws.com",

	Rules: []Rule{
		{
			Type:     "aws_api_gateway_rest_api",
			Identity: Fields{"id": {{"response.id", ""}}},
			Calls:    []string{"CreateRestApi", "ImportRestApi"},
			Seen:     []string{"CreateRestApi"},
		},
		{
			Type:     "aws_api_gateway_rest_api",
			Identity: Fields{"id": {{"request.restApiId", ""}}},
			Calls:    []string{"DeleteRestApi", "PutRestApi", "UpdateRestApi"},
			Seen:     []string{"DeleteRestApi", "UpdateRestApi"},
		},
		{
			Type:     "aws_api_gateway_rest_api",
			Identity: Fields{"id": {{"request.resourceArn", RestAPIOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type: "aws_api_gateway_resource",
			Identity: Fields{
				"id":          {{"response.id", ""}},
				"rest_api_id": {{"request.restApiId", ""}},
			},
			Calls: []string{"CreateResource"},
			Seen:  []string{"CreateResource"},
		},
		{
			Type: "aws_api_gateway_resource",
			Identity: Fields{
				"id":          {{"request.resourceId", ""}},
				"rest_api_id": {{"request.restApiId", ""}},
			},
			Calls: []string{"DeleteResource", "UpdateResource"},
			Seen:  []string{"DeleteResource"},
		},
		{
			Type: "aws_api_gateway_deployment",
			Identity: Fields{
				"id":          {{"response.id", ""}},
				"rest_api_id": {{"request.restApiId", ""}},
			},
			Calls: []string{"CreateDeployment"},
			Seen:  []string{"CreateDeployment"},
		},
		{
			Type: "aws_api_gateway_deployment",
			Identity: Fields{
				"id":          {{"request.deploymentId", ""}},
				"rest_api_id": {{"request.restApiId", ""}},
			},
			Calls: []string{"DeleteDeployment", "UpdateDeployment"},
			Seen:  []string{"DeleteDeployment", "UpdateDeployment"},
		},
		{
			Type:     "aws_api_gateway_method",
			Identity: method,
			Calls:    []string{"DeleteMethod", "PutMethod", "UpdateMethod"},
			Seen:     []string{"DeleteMethod", "PutMethod", "UpdateMethod"},
		},
		{
			Type:     "aws_api_gateway_method_response",
			Identity: withStatus(method),
			Calls:    []string{"DeleteMethodResponse", "PutMethodResponse", "UpdateMethodResponse"},
			Seen:     []string{"DeleteMethodResponse", "PutMethodResponse"},
		},
		{
			Type:     "aws_api_gateway_integration",
			Identity: method,
			Calls:    []string{"DeleteIntegration", "PutIntegration", "UpdateIntegration"},
			Seen:     []string{"DeleteIntegration", "PutIntegration", "UpdateIntegration"},
		},
		{
			Type:     "aws_api_gateway_integration_response",
			Identity: withStatus(method),
			Calls:    []string{"DeleteIntegrationResponse", "PutIntegrationResponse", "UpdateIntegrationResponse"},
			Seen:     []string{"DeleteIntegrationResponse", "PutIntegrationResponse"},
		},
		{
			Type:     "aws_api_gateway_domain_name_access_association",
			Identity: Fields{"arn": {{"response.domainNameAccessAssociationArn", ""}}},
			Calls:    []string{"CreateDomainNameAccessAssociation"},
		},
		{
			Type:     "aws_api_gateway_domain_name_access_association",
			Identity: Fields{"arn": {{"request.domainNameAccessAssociationArn", ""}}},
			Calls:    []string{"DeleteDomainNameAccessAssociation", "RejectDomainNameAccessAssociation"},
		},
		{
			Type:     "aws_api_gateway_domain_name_access_association",
			Identity: Fields{"arn": {{"request.resourceArn", DomainNameAccessAssociationARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
		},
		{
			Type:     "aws_apigatewayv2_api",
			Identity: Fields{"id": {{"response.apiId", ""}}},
			Calls:    []string{"CreateApi", "ImportApi"},
			Seen:     []string{"CreateApi"},
		},
		{
			Type:     "aws_apigatewayv2_api",
			Identity: Fields{"id": {{"request.apiId", ""}}},
			Calls:    []string{"DeleteApi", "DeleteCorsConfiguration", "ReimportApi", "UpdateApi"},
			Seen:     []string{"DeleteApi", "UpdateApi"},
		},
		{
			// The tag calls of HTTP and WebSocket APIs are recorded with
			// resource-arn, the name in their URL.
			Type:     "aws_apigatewayv2_api",
			Identity: Fields{"id": {{"request.resource-arn", APIOfARN}, {"request.resourceArn", APIOfARN}}},
			Calls:    []string{"TagResource", "UntagResource"},
			Seen:     []string{"TagResource"},
		},
		{
			Type: "aws_apigatewayv2_integration",
			Identity: Fields{
				"api_id": {{"request.apiId", ""}},
				"id":     {{"response.integrationId", ""}},
			},
			Calls: []string{"CreateIntegration"},
			Seen:  []string{"CreateIntegration"},
		},
		{
			Type: "aws_apigatewayv2_integration",
			Identity: Fields{
				"api_id": {{"request.apiId", ""}},
				"id":     {{"request.integrationId", ""}},
			},
			Calls: []string{"DeleteIntegration", "UpdateIntegration"},
		},
		{
			Type: "aws_apigatewayv2_route",
			Identity: Fields{
				"api_id": {{"request.apiId", ""}},
				"id":     {{"response.routeId", ""}},
			},
			Calls: []string{"CreateRoute"},
			Seen:  []string{"CreateRoute"},
		},
		{
			Type: "aws_apigatewayv2_route",
			Identity: Fields{
				"api_id": {{"request.apiId", ""}},
				"id":     {{"request.routeId", ""}},
			},
			Calls: []string{"DeleteRoute", "DeleteRouteRequestParameter", "UpdateRoute"},
			Seen:  []string{"DeleteRoute", "UpdateRoute"},
		},
		// What goes with what it belongs to.
		goesWithRestAPI("aws_api_gateway_deployment"),
		goesWithRestAPI("aws_api_gateway_resource"),
		goesWithRestAPI("aws_api_gateway_method"),
		goesWithRestAPI("aws_api_gateway_method_response"),
		goesWithRestAPI("aws_api_gateway_integration"),
		goesWithRestAPI("aws_api_gateway_integration_response"),
		goesWithResource("aws_api_gateway_method"),
		goesWithResource("aws_api_gateway_method_response"),
		goesWithResource("aws_api_gateway_integration"),
		goesWithResource("aws_api_gateway_integration_response"),
		{
			Type:     "aws_api_gateway_method_response",
			Identity: method,
			GoesWith: []string{"DeleteMethod"},
			Seen:     []string{"DeleteMethod"},
		},
		{
			Type:     "aws_api_gateway_integration",
			Identity: method,
			GoesWith: []string{"DeleteMethod"},
			Seen:     []string{"DeleteMethod"},
		},
		{
			Type:     "aws_api_gateway_integration_response",
			Identity: method,
			GoesWith: []string{"DeleteIntegration", "DeleteMethod"},
			Seen:     []string{"DeleteIntegration", "DeleteMethod"},
		},
		{
			Type:     "aws_apigatewayv2_integration",
			Identity: Fields{"api_id": {{"request.apiId", ""}}},
			GoesWith: []string{"DeleteApi", "ReimportApi"},
			Seen:     []string{"DeleteApi"},
		},
		{
			Type:     "aws_apigatewayv2_route",
			Identity: Fields{"api_id": {{"request.apiId", ""}}},
			GoesWith: []string{"DeleteApi", "ReimportApi"},
			Seen:     []string{"DeleteApi"},
		},
	},
	Unnamed: map[string][]Form{
		"TagResource":               apigatewayTagged,
		"UntagResource":             apigatewayTagged,
		"CreateDeployment":          {apigatewayV2("aws_apigatewayv2_deployment")},
		"DeleteDeployment":          {apigatewayV2("aws_apigatewayv2_deployment")},
		"UpdateDeployment":          {apigatewayV2("aws_apigatewayv2_deployment")},
		"DeleteIntegrationResponse": {apigatewayV2("aws_apigatewayv2_integration_response")},
		"UpdateIntegrationResponse": {apigatewayV2("aws_apigatewayv2_integration_response")},
	},

	NotMapped: map[string][]string{
		"aws_api_gateway_account has no identity":                                        {"UpdateAccount"},
		"aws_api_gateway_api_key has no identity":                                        {"CreateApiKey", "DeleteApiKey", "ImportApiKeys", "UpdateApiKey"},
		"aws_api_gateway_authorizer and aws_apigatewayv2_authorizer have no identity":    {"CreateAuthorizer", "DeleteAuthorizer", "UpdateAuthorizer"},
		"aws_api_gateway_base_path_mapping has no identity":                              {"CreateBasePathMapping", "DeleteBasePathMapping", "UpdateBasePathMapping"},
		"aws_api_gateway_client_certificate has no identity":                             {"DeleteClientCertificate", "GenerateClientCertificate", "UpdateClientCertificate"},
		"aws_api_gateway_documentation_part has no identity":                             {"CreateDocumentationPart", "DeleteDocumentationPart", "ImportDocumentationParts", "UpdateDocumentationPart"},
		"aws_api_gateway_documentation_version has no identity":                          {"CreateDocumentationVersion", "DeleteDocumentationVersion", "UpdateDocumentationVersion"},
		"aws_api_gateway_domain_name and aws_apigatewayv2_domain_name have no identity":  {"CreateDomainName", "DeleteDomainName", "UpdateDomainName"},
		"aws_api_gateway_gateway_response has no identity":                               {"DeleteGatewayResponse", "PutGatewayResponse", "UpdateGatewayResponse"},
		"aws_api_gateway_model and aws_apigatewayv2_model have no identity":              {"CreateModel", "DeleteModel", "UpdateModel"},
		"aws_api_gateway_request_validator has no identity":                              {"CreateRequestValidator", "DeleteRequestValidator", "UpdateRequestValidator"},
		"the stages of both APIs and aws_api_gateway_method_settings have no identity":   {"CreateStage", "DeleteAccessLogSettings", "DeleteRouteSettings", "DeleteStage", "UpdateStage"},
		"aws_api_gateway_usage_plan and aws_api_gateway_usage_plan_key have no identity": {"CreateUsagePlan", "CreateUsagePlanKey", "DeleteUsagePlan", "DeleteUsagePlanKey", "UpdateUsage", "UpdateUsagePlan"},
		"aws_api_gateway_vpc_link and aws_apigatewayv2_vpc_link have no identity":        {"CreateVpcLink", "DeleteVpcLink", "UpdateVpcLink"},
		"aws_apigatewayv2_api_mapping has no identity":                                   {"CreateApiMapping", "DeleteApiMapping", "UpdateApiMapping"},
		"aws_apigatewayv2_integration_response has no identity":                          {"CreateIntegrationResponse"},
		"aws_apigatewayv2_route_response has no identity":                                {"CreateRouteResponse", "DeleteRouteResponse", "UpdateRouteResponse"},
		"aws_apigatewayv2_routing_rule has no identity":                                  {"CreateRoutingRule", "DeleteRoutingRule", "PutRoutingRule"},
		"no resource type manages a portal, or the web ACL of a stage by this call":      {"CreatePortal", "CreatePortalProduct", "CreateProductPage", "CreateProductRestEndpointPage", "DeletePortal", "DeletePortalProduct", "DeletePortalProductSharingPolicy", "DeleteProductPage", "DeleteProductRestEndpointPage", "DisablePortal", "PreviewPortal", "PublishPortal", "PutPortalProductSharingPolicy", "SetWebACL", "UpdatePortal", "UpdatePortalProduct", "UpdateProductPage", "UpdateProductRestEndpointPage"},
	},
	Ignored: map[string][]string{
		"it flushes a cache or tests a call, and configures nothing": {
			"FlushStageAuthorizersCache", "FlushStageCache", "ResetAuthorizersCache", "TestInvokeAuthorizer", "TestInvokeMethod",
		},
	},
}

// method is where a call names a REST API's method.
var method = Fields{
	"rest_api_id": {{"request.restApiId", ""}},
	"resource_id": {{"request.resourceId", ""}},
	"http_method": {{"request.httpMethod", ""}},
}

func withStatus(f Fields) Fields {
	out := Fields{"status_code": {{"request.statusCode", ""}}}
	for name, from := range f {
		out[name] = from
	}
	return out
}

func goesWithRestAPI(typ string) Rule {
	return Rule{
		Type: typ, Identity: Fields{"rest_api_id": {{"request.restApiId", ""}}},
		GoesWith: []string{"DeleteRestApi", "PutRestApi"}, Seen: []string{"DeleteRestApi"},
	}
}

func goesWithResource(typ string) Rule {
	return Rule{
		Type: typ,
		Identity: Fields{
			"rest_api_id": {{"request.restApiId", ""}},
			"resource_id": {{"request.resourceId", ""}},
		},
		GoesWith: []string{"DeleteResource"},
		Seen:     []string{"DeleteResource"},
	}
}

// apigatewayTagged are the objects of either API that a tag call names and
// that have no identity. A REST API's tag calls are recorded with resourceArn,
// and an HTTP or WebSocket API's with resource-arn.
var apigatewayTagged = slices.Concat(
	kinds("request.resourceArn", "a stage has no identity", "/restapis/*/stages/"),
	kinds("request.resource-arn", "a stage has no identity", "/apis/*/stages/"),
	kinds("request.resourceArn", "aws_api_gateway_usage_plan has no identity", "/usageplans/"),
	kinds("request.resourceArn", "aws_api_gateway_api_key has no identity", "/apikeys/"),
	kinds("request.resourceArn", "aws_api_gateway_client_certificate has no identity", "/clientcertificates/"),
	kinds("request.resourceArn", "the domain names of both APIs have no identity", "/domainnames/"),
	kinds("request.resource-arn", "the domain names of both APIs have no identity", "/domainnames/"),
	kinds("request.resourceArn", "the VPC links of both APIs have no identity", "/vpclinks/"),
	kinds("request.resource-arn", "the VPC links of both APIs have no identity", "/vpclinks/"),
)

// apigatewayV2 is the form of a call of HTTP and WebSocket APIs that has the
// name of a REST API's: it names an API by apiId, for a type that has no
// identity.
func apigatewayV2(typ string) Form {
	return Form{At: "request.apiId", Why: "HTTP and WebSocket APIs have a call of this name, for " + typ + ", which has no identity"}
}
