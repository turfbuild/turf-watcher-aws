data "aws_caller_identity" "me" {}

resource "aws_kinesis_stream" "s" {
  name             = "twa-cap-stream"
  shard_count      = 1
  retention_period = var.phase == 1 ? 24 : 48
  stream_mode_details {
    stream_mode = "PROVISIONED"
  }
}

resource "aws_kinesis_stream_consumer" "c" {
  name       = "twa-cap-consumer"
  stream_arn = aws_kinesis_stream.s.arn
}

resource "aws_kinesis_resource_policy" "p" {
  resource_arn = aws_kinesis_stream.s.arn
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Sid       = var.phase == 1 ? "one" : "two"
      Effect    = "Allow"
      Principal = { AWS = "arn:aws:iam::${data.aws_caller_identity.me.account_id}:root" }
      Action    = "kinesis:DescribeStreamSummary"
      Resource  = aws_kinesis_stream.s.arn
    }]
  })
}
