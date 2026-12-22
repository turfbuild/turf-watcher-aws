resource "aws_sns_topic" "t" {
  name         = "twa-cap-topic"
  display_name = var.phase == 1 ? "one" : "two"
}

resource "aws_sqs_queue" "q" {
  name = "twa-cap-sns-q"
}

resource "aws_sns_topic_subscription" "s" {
  topic_arn            = aws_sns_topic.t.arn
  protocol             = "sqs"
  endpoint             = aws_sqs_queue.q.arn
  raw_message_delivery = var.phase == 2
}

data "aws_caller_identity" "me" {}

resource "aws_sns_topic_policy" "p" {
  arn = aws_sns_topic.t.arn
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Sid       = var.phase == 1 ? "one" : "two"
      Effect    = "Allow"
      Principal = { AWS = "arn:aws:iam::${data.aws_caller_identity.me.account_id}:root" }
      Action    = "sns:Publish"
      Resource  = aws_sns_topic.t.arn
    }]
  })
}

# aws_sns_topic_data_protection_policy: PutDataProtectionPolicy is not supported in us-west-2 (InvalidAction)
