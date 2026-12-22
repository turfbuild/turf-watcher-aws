resource "aws_cloudwatch_metric_alarm" "a" {
  alarm_name          = "twa-cap-alarm"
  namespace           = "AWS/SQS"
  metric_name         = "NumberOfMessagesSent"
  dimensions          = { QueueName = "twa-cap-none" }
  statistic           = "Sum"
  period              = 300
  evaluation_periods  = 1
  comparison_operator = "GreaterThanThreshold"
  threshold           = var.phase == 1 ? 10 : 20
}

resource "aws_cloudwatch_composite_alarm" "c" {
  alarm_name        = "twa-cap-composite"
  alarm_rule        = "ALARM(${aws_cloudwatch_metric_alarm.a.alarm_name})"
  alarm_description = var.phase == 1 ? "one" : "two"
}

resource "aws_cloudwatch_dashboard" "d" {
  dashboard_name = "twa-cap-dash"
  dashboard_body = jsonencode({
    widgets = [{
      type       = "text", x = 0, y = 0, width = 6, height = 2
      properties = { markdown = var.phase == 1 ? "one" : "two" }
    }]
  })
}
