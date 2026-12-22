resource "aws_s3_bucket" "b" {
  bucket        = "twa-cap-firehose-${data.aws_caller_identity.me.account_id}"
  force_destroy = true
}

data "aws_caller_identity" "me" {}

resource "aws_iam_role" "r" {
  name = "twa-cap-firehose"
  assume_role_policy = jsonencode({
    Version   = "2012-10-17"
    Statement = [{ Effect = "Allow", Principal = { Service = "firehose.amazonaws.com" }, Action = "sts:AssumeRole" }]
  })
}

resource "aws_iam_role_policy" "p" {
  name = "s3"
  role = aws_iam_role.r.id
  policy = jsonencode({
    Version   = "2012-10-17"
    Statement = [{ Effect = "Allow", Action = ["s3:PutObject", "s3:GetBucketLocation", "s3:ListBucket"], Resource = [aws_s3_bucket.b.arn, "${aws_s3_bucket.b.arn}/*"] }]
  })
}

resource "aws_kinesis_firehose_delivery_stream" "d" {
  name        = "twa-cap-delivery"
  destination = "extended_s3"
  extended_s3_configuration {
    role_arn           = aws_iam_role.r.arn
    bucket_arn         = aws_s3_bucket.b.arn
    buffering_interval = var.phase == 1 ? 300 : 600
  }
  depends_on = [aws_iam_role_policy.p]
}
