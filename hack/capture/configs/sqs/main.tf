resource "aws_sqs_queue" "dlq" {
  name = "twa-cap-dlq"
}

resource "aws_sqs_queue" "q" {
  name                       = "twa-cap-q"
  visibility_timeout_seconds = var.phase == 1 ? 30 : 60
}

resource "aws_sqs_queue_redrive_policy" "r" {
  queue_url = aws_sqs_queue.q.id
  redrive_policy = jsonencode({
    deadLetterTargetArn = aws_sqs_queue.dlq.arn
    maxReceiveCount     = var.phase == 1 ? 4 : 5
  })
}

resource "aws_sqs_queue_redrive_allow_policy" "a" {
  queue_url = aws_sqs_queue.dlq.id
  redrive_allow_policy = jsonencode({
    redrivePermission = "byQueue",
    sourceQueueArns   = [aws_sqs_queue.q.arn]
  })
}

data "aws_caller_identity" "me" {}

resource "aws_sqs_queue_policy" "p" {
  queue_url = aws_sqs_queue.q.id
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Sid       = var.phase == 1 ? "one" : "two"
      Effect    = "Allow"
      Principal = { AWS = "arn:aws:iam::${data.aws_caller_identity.me.account_id}:root" }
      Action    = "sqs:SendMessage"
      Resource  = aws_sqs_queue.q.arn
    }]
  })
}
