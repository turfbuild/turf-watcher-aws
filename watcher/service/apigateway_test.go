package service

import "testing"

// The calls of a capture that created, changed and destroyed one object of
// each kind, with the Terraform provider and by hand.
func TestAPIGatewayEvents(t *testing.T) {
	testEvents(t, apigateway, map[string]string{
		"CreateApi":         "apigatewayv2_api id=fghij67890",
		"CreateDeployment":  "api_gateway_deployment id=dep123 rest_api_id=abcde12345",
		"CreateIntegration": "apigatewayv2_integration api_id=fghij67890 id=int1234",
		"CreateResource":    "api_gateway_resource id=res123 rest_api_id=abcde12345",
		"CreateRestApi":     "api_gateway_rest_api id=abcde12345",
		"CreateRoute":       "apigatewayv2_route api_id=fghij67890 id=rte1234",
		"CreateStage":       "not_mapped",
		"DeleteApi": lines(
			"+apigatewayv2_integration api_id=fghij67890",
			"+apigatewayv2_route api_id=fghij67890",
			"apigatewayv2_api id=fghij67890",
		),
		"DeleteDeployment": "api_gateway_deployment id=dep123 rest_api_id=abcde12345",
		"DeleteIntegration": lines(
			"+api_gateway_integration_response http_method=GET resource_id=res123 rest_api_id=abcde12345",
			"api_gateway_integration http_method=GET resource_id=res123 rest_api_id=abcde12345",
		),
		"DeleteIntegrationResponse": "api_gateway_integration_response http_method=GET resource_id=res123 rest_api_id=abcde12345 status_code=200",
		"DeleteMethod": lines(
			"+api_gateway_integration http_method=GET resource_id=res123 rest_api_id=abcde12345",
			"+api_gateway_integration_response http_method=GET resource_id=res123 rest_api_id=abcde12345",
			"+api_gateway_method_response http_method=GET resource_id=res123 rest_api_id=abcde12345",
			"api_gateway_method http_method=GET resource_id=res123 rest_api_id=abcde12345",
		),
		"DeleteMethodResponse": "api_gateway_method_response http_method=GET resource_id=res123 rest_api_id=abcde12345 status_code=200",
		"DeleteResource": lines(
			"+api_gateway_integration resource_id=res123 rest_api_id=abcde12345",
			"+api_gateway_integration_response resource_id=res123 rest_api_id=abcde12345",
			"+api_gateway_method resource_id=res123 rest_api_id=abcde12345",
			"+api_gateway_method_response resource_id=res123 rest_api_id=abcde12345",
			"api_gateway_resource id=res123 rest_api_id=abcde12345",
		),
		"DeleteRestApi": lines(
			"+api_gateway_deployment rest_api_id=abcde12345",
			"+api_gateway_integration rest_api_id=abcde12345",
			"+api_gateway_integration_response rest_api_id=abcde12345",
			"+api_gateway_method rest_api_id=abcde12345",
			"+api_gateway_method_response rest_api_id=abcde12345",
			"+api_gateway_resource rest_api_id=abcde12345",
			"api_gateway_rest_api id=abcde12345",
		),
		"DeleteRoute":            "apigatewayv2_route api_id=fghij67890 id=rte1234",
		"DeleteStage":            "not_mapped",
		"PutIntegration":         "api_gateway_integration http_method=GET resource_id=res123 rest_api_id=abcde12345",
		"PutIntegrationResponse": "api_gateway_integration_response http_method=GET resource_id=res123 rest_api_id=abcde12345 status_code=200",
		"PutMethod":              "api_gateway_method http_method=GET resource_id=res123 rest_api_id=abcde12345",
		"PutMethodResponse":      "api_gateway_method_response http_method=GET resource_id=res123 rest_api_id=abcde12345 status_code=200",
		"TagResource":            "apigatewayv2_api id=fghij67890",
		"UntagResource":          "unnamed",
		"UpdateApi":              "apigatewayv2_api id=fghij67890",
		"UpdateDeployment":       "api_gateway_deployment id=dep123 rest_api_id=abcde12345",
		"UpdateIntegration":      "api_gateway_integration http_method=GET resource_id=res123 rest_api_id=abcde12345",
		"UpdateMethod":           "api_gateway_method http_method=GET resource_id=res123 rest_api_id=abcde12345",
		"UpdateRestApi":          "api_gateway_rest_api id=abcde12345",
		"UpdateRoute":            "apigatewayv2_route api_id=fghij67890 id=rte1234",
		"UpdateStage":            "not_mapped",
	})
}

func TestAPIGatewayModel(t *testing.T) {
	const m = `"restApiId":"r1","resourceId":"res1","httpMethod":"GET"`
	const named = "http_method=GET resource_id=res1 rest_api_id=r1"
	testModelled(t, apigateway, []modelled{
		// Recorded: the tag calls of HTTP and WebSocket APIs spell their ARN resource-arn.
		{"UntagResource", `{"tagKeys":"team","resource-arn":"arn:aws:apigateway:us-west-2::/apis/a1"}`, "", "apigatewayv2_api id=a1"},
		{"TagResource", `{"resource-arn":"arn:aws:apigateway:us-west-2::/apis/a1/stages/prod"}`, "", "unnamed"},
		{"CreateRestApi", `{"name":"shop"}`, `{"id":"r1","rootResourceId":"root"}`, "api_gateway_rest_api id=r1"},
		{"UpdateRestApi", `{"restApiId":"r1","patchOperations":[]}`, "", "api_gateway_rest_api id=r1"},
		{"DeleteRestApi", `{"restApiId":"r1"}`, "", lines(
			"api_gateway_rest_api id=r1", "+api_gateway_deployment rest_api_id=r1", "+api_gateway_integration rest_api_id=r1",
			"+api_gateway_integration_response rest_api_id=r1", "+api_gateway_method rest_api_id=r1",
			"+api_gateway_method_response rest_api_id=r1", "+api_gateway_resource rest_api_id=r1",
		)},
		{"TagResource", `{"resourceArn":"arn:aws:apigateway:us-west-2::/restapis/r1"}`, "", "api_gateway_rest_api id=r1"},
		{"TagResource", `{"resourceArn":"arn:aws:apigateway:us-west-2::/restapis/r1/stages/prod"}`, "", "unnamed"},
		{"TagResource", `{"resourceArn":"arn:aws:apigateway:us-west-2::/apis/a1"}`, "", "apigatewayv2_api id=a1"},
		{"CreateResource", `{"restApiId":"r1","parentId":"root","pathPart":"items"}`, `{"id":"res1"}`, "api_gateway_resource id=res1 rest_api_id=r1"},
		{"DeleteResource", `{"restApiId":"r1","resourceId":"res1"}`, "", lines(
			"api_gateway_resource id=res1 rest_api_id=r1", "+api_gateway_integration resource_id=res1 rest_api_id=r1",
			"+api_gateway_integration_response resource_id=res1 rest_api_id=r1", "+api_gateway_method resource_id=res1 rest_api_id=r1",
			"+api_gateway_method_response resource_id=res1 rest_api_id=r1",
		)},
		{"PutMethod", `{` + m + `,"authorizationType":"NONE"}`, "", "api_gateway_method " + named},
		{"DeleteMethod", `{` + m + `}`, "", lines(
			"api_gateway_method "+named, "+api_gateway_integration "+named, "+api_gateway_integration_response "+named,
			"+api_gateway_method_response "+named,
		)},
		{"PutMethodResponse", `{` + m + `,"statusCode":"200"}`, "", "api_gateway_method_response " + named + " status_code=200"},
		{"PutIntegration", `{` + m + `,"type":"AWS_PROXY"}`, "", "api_gateway_integration " + named},
		{"UpdateIntegrationResponse", `{` + m + `,"statusCode":"200"}`, "", "api_gateway_integration_response " + named + " status_code=200"},
		{"CreateDeployment", `{"restApiId":"r1","stageName":"prod"}`, `{"id":"d1"}`, "api_gateway_deployment id=d1 rest_api_id=r1"},
		// HTTP and WebSocket APIs have calls of the same names.
		{"CreateDeployment", `{"apiId":"a1","stageName":"prod"}`, `{"deploymentId":"d1"}`, "unnamed"},
		{"DeleteIntegration", `{"apiId":"a1","integrationId":"i1"}`, "", "apigatewayv2_integration api_id=a1 id=i1"},
		{"DeleteIntegration", `{` + m + `}`, "", lines("api_gateway_integration "+named, "+api_gateway_integration_response "+named)},
		{"CreateApi", `{"name":"chat","protocolType":"WEBSOCKET"}`, `{"apiId":"a1"}`, "apigatewayv2_api id=a1"},
		{"ReimportApi", `{"apiId":"a1"}`, "", lines(
			"apigatewayv2_api id=a1", "+apigatewayv2_integration api_id=a1", "+apigatewayv2_route api_id=a1",
		)},
		{"CreateRoute", `{"apiId":"a1","routeKey":"$default"}`, `{"routeId":"rt1"}`, "apigatewayv2_route api_id=a1 id=rt1"},
		{"DeleteRouteRequestParameter", `{"apiId":"a1","routeId":"rt1","requestParameterKey":"k"}`, "", "apigatewayv2_route api_id=a1 id=rt1"},
		{"CreateDomainNameAccessAssociation", `{}`, `{"domainNameAccessAssociationArn":"arn:aws:apigateway:us-west-2:111122223333:/domainnameaccessassociations/x"}`,
			"api_gateway_domain_name_access_association arn=arn:aws:apigateway:us-west-2:111122223333:/domainnameaccessassociations/x"},
		{"FlushStageCache", `{"restApiId":"r1","stageName":"prod"}`, "", "ignored"},
	})
}
