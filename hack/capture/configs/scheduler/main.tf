resource "aws_sqs_queue" "q" {
  name = "twa-cap-sched-q"
}

resource "aws_iam_role" "r" {
  name = "twa-cap-scheduler"
  assume_role_policy = jsonencode({
    Version   = "2012-10-17"
    Statement = [{ Effect = "Allow", Principal = { Service = "scheduler.amazonaws.com" }, Action = "sts:AssumeRole" }]
  })
}

resource "aws_scheduler_schedule_group" "g" {
  name = "twa-cap-group"
}

resource "aws_scheduler_schedule" "s" {
  name        = "twa-cap-schedule"
  group_name  = aws_scheduler_schedule_group.g.name
  description = var.phase == 1 ? "one" : "two"
  state       = "DISABLED"
  flexible_time_window {
    mode = "OFF"
  }
  schedule_expression = "at(2030-01-01T00:00:00)"
  target {
    arn      = aws_sqs_queue.q.arn
    role_arn = aws_iam_role.r.arn
  }
}

resource "aws_scheduler_schedule" "d" {
  name        = "twa-cap-default"
  description = var.phase == 1 ? "one" : "two"
  state       = "DISABLED"
  flexible_time_window {
    mode = "OFF"
  }
  schedule_expression = "at(2030-01-01T00:00:00)"
  target {
    arn      = aws_sqs_queue.q.arn
    role_arn = aws_iam_role.r.arn
  }
}
