package service

import "testing"

func TestAPIGatewayModel(t *testing.T) {
	const m = `"restApiId":"r1","resourceId":"res1","httpMethod":"GET"`
	const named = "http_method=GET resource_id=res1 rest_api_id=r1"
	testModelled(t, apigateway, []modelled{
		{"CreateRestApi", `{"name":"shop"}`, `{"id":"r1","rootResourceId":"root"}`, "api_gateway_rest_api id=r1"},
		{"UpdateRestApi", `{"restApiId":"r1","patchOperations":[]}`, "", "api_gateway_rest_api id=r1"},
		{"DeleteRestApi", `{"restApiId":"r1"}`, "", lines(
			"api_gateway_rest_api id=r1", "+api_gateway_deployment rest_api_id=r1", "+api_gateway_integration rest_api_id=r1",
			"+api_gateway_integration_response rest_api_id=r1", "+api_gateway_method rest_api_id=r1",
			"+api_gateway_method_response rest_api_id=r1", "+api_gateway_resource rest_api_id=r1",
		)},
		{"TagResource", `{"resourceArn":"arn:aws:apigateway:us-west-2::/restapis/r1"}`, "", "api_gateway_rest_api id=r1"},
		{"TagResource", `{"resourceArn":"arn:aws:apigateway:us-west-2::/restapis/r1/stages/prod"}`, "", ""},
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
