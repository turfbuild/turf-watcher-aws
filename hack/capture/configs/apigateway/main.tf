resource "aws_api_gateway_rest_api" "r" {
  name        = "twa-cap-rest"
  description = var.phase == 1 ? "one" : "two"
}

resource "aws_api_gateway_resource" "res" {
  rest_api_id = aws_api_gateway_rest_api.r.id
  parent_id   = aws_api_gateway_rest_api.r.root_resource_id
  path_part   = "twa"
}

resource "aws_api_gateway_method" "m" {
  rest_api_id      = aws_api_gateway_rest_api.r.id
  resource_id      = aws_api_gateway_resource.res.id
  http_method      = "GET"
  authorization    = "NONE"
  api_key_required = var.phase == 2
}

resource "aws_api_gateway_integration" "i" {
  rest_api_id       = aws_api_gateway_rest_api.r.id
  resource_id       = aws_api_gateway_resource.res.id
  http_method       = aws_api_gateway_method.m.http_method
  type              = "MOCK"
  request_templates = { "application/json" = var.phase == 1 ? "{\"statusCode\": 200}" : "{\"statusCode\":200}" }
}

resource "aws_api_gateway_method_response" "mr" {
  rest_api_id = aws_api_gateway_rest_api.r.id
  resource_id = aws_api_gateway_resource.res.id
  http_method = aws_api_gateway_method.m.http_method
  status_code = "200"
}

resource "aws_api_gateway_integration_response" "ir" {
  rest_api_id        = aws_api_gateway_rest_api.r.id
  resource_id        = aws_api_gateway_resource.res.id
  http_method        = aws_api_gateway_method.m.http_method
  status_code        = aws_api_gateway_method_response.mr.status_code
  response_templates = { "application/json" = var.phase == 1 ? "one" : "two" }
  depends_on         = [aws_api_gateway_integration.i]
}

resource "aws_api_gateway_deployment" "d" {
  rest_api_id = aws_api_gateway_rest_api.r.id
  description = var.phase == 1 ? "one" : "two"
  depends_on  = [aws_api_gateway_integration_response.ir]
}

resource "aws_api_gateway_stage" "s" {
  rest_api_id   = aws_api_gateway_rest_api.r.id
  deployment_id = aws_api_gateway_deployment.d.id
  stage_name    = "twacap"
  description   = var.phase == 1 ? "one" : "two"
}

resource "aws_apigatewayv2_api" "h" {
  name          = "twa-cap-http"
  protocol_type = "HTTP"
  description   = var.phase == 1 ? "one" : "two"
}

resource "aws_apigatewayv2_integration" "hi" {
  api_id               = aws_apigatewayv2_api.h.id
  integration_type     = "HTTP_PROXY"
  integration_method   = "GET"
  integration_uri      = "https://example.com"
  timeout_milliseconds = var.phase == 1 ? 29000 : 20000
}

resource "aws_apigatewayv2_route" "hr" {
  api_id    = aws_apigatewayv2_api.h.id
  route_key = var.phase == 1 ? "GET /one" : "GET /two"
  target    = "integrations/${aws_apigatewayv2_integration.hi.id}"
}

resource "aws_apigatewayv2_stage" "hs" {
  api_id      = aws_apigatewayv2_api.h.id
  name        = "twacap"
  description = var.phase == 1 ? "one" : "two"
}
