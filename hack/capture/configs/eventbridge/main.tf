resource "aws_cloudwatch_event_bus" "b" {
  name        = "twa-cap-bus"
  description = var.phase == 1 ? "one" : "two"
}

resource "aws_sqs_queue" "q" {
  name = "twa-cap-events-q"
}

resource "aws_cloudwatch_event_rule" "default_bus" {
  name          = "twa-cap-rule"
  description   = var.phase == 1 ? "one" : "two"
  event_pattern = jsonencode({ source = ["twa.cap"] })
}

resource "aws_cloudwatch_event_target" "t" {
  rule      = aws_cloudwatch_event_rule.default_bus.name
  target_id = "twa-cap-target"
  arn       = aws_sqs_queue.q.arn
  input     = var.phase == 1 ? "{\"p\":1}" : "{\"p\":2}"
}

resource "aws_cloudwatch_event_rule" "custom_bus" {
  name           = "twa-cap-rule-custom"
  event_bus_name = aws_cloudwatch_event_bus.b.name
  description    = var.phase == 1 ? "one" : "two"
  event_pattern  = jsonencode({ source = ["twa.cap"] })
}

resource "aws_cloudwatch_event_target" "tc" {
  rule           = aws_cloudwatch_event_rule.custom_bus.name
  event_bus_name = aws_cloudwatch_event_bus.b.name
  target_id      = "twa-cap-target-custom"
  arn            = aws_sqs_queue.q.arn
}

resource "aws_cloudwatch_event_archive" "a" {
  name             = "twa-cap-archive"
  event_source_arn = aws_cloudwatch_event_bus.b.arn
  retention_days   = var.phase == 1 ? 1 : 2
}

resource "aws_cloudwatch_event_connection" "c" {
  name               = "twa-cap-conn"
  authorization_type = "API_KEY"
  description        = var.phase == 1 ? "one" : "two"
  auth_parameters {
    api_key {
      key   = "x-twa"
      value = "twa-cap"
    }
  }
}

resource "aws_cloudwatch_event_api_destination" "d" {
  name                = "twa-cap-dest"
  connection_arn      = aws_cloudwatch_event_connection.c.arn
  invocation_endpoint = "https://example.com/twa"
  http_method         = var.phase == 1 ? "POST" : "PUT"
}
