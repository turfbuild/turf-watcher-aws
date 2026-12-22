resource "aws_iam_role" "r" {
  name = "twa-cap-sfn"
  assume_role_policy = jsonencode({
    Version   = "2012-10-17"
    Statement = [{ Effect = "Allow", Principal = { Service = "states.amazonaws.com" }, Action = "sts:AssumeRole" }]
  })
}

resource "aws_sfn_state_machine" "m" {
  name     = "twa-cap-sm"
  role_arn = aws_iam_role.r.arn
  publish  = true
  definition = jsonencode({
    Comment = var.phase == 1 ? "one" : "two"
    StartAt = "P"
    States  = { P = { Type = "Pass", End = true } }
  })
}

resource "aws_sfn_alias" "a" {
  name        = "twa-cap-alias"
  description = var.phase == 1 ? "one" : "two"
  routing_configuration {
    state_machine_version_arn = aws_sfn_state_machine.m.state_machine_version_arn
    weight                    = 100
  }
}

resource "aws_sfn_activity" "act" {
  name = "twa-cap-activity"
}
