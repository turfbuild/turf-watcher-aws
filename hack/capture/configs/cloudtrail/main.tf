data "aws_caller_identity" "me" {}

resource "aws_s3_bucket" "b" {
  bucket        = "twa-cap-trail-${data.aws_caller_identity.me.account_id}"
  force_destroy = true
}

resource "aws_s3_bucket_policy" "p" {
  bucket = aws_s3_bucket.b.id
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      { Sid = "acl", Effect = "Allow", Principal = { Service = "cloudtrail.amazonaws.com" }, Action = "s3:GetBucketAcl", Resource = aws_s3_bucket.b.arn },
      { Sid = "write", Effect = "Allow", Principal = { Service = "cloudtrail.amazonaws.com" }, Action = "s3:PutObject",
      Resource = "${aws_s3_bucket.b.arn}/AWSLogs/${data.aws_caller_identity.me.account_id}/*", Condition = { StringEquals = { "s3:x-amz-acl" = "bucket-owner-full-control" } } },
    ]
  })
}

resource "aws_cloudtrail" "t" {
  name                          = "twa-cap-trail"
  s3_bucket_name                = aws_s3_bucket.b.id
  is_multi_region_trail         = false
  include_global_service_events = var.phase == 1
  event_selector {
    read_write_type           = var.phase == 1 ? "All" : "WriteOnly"
    include_management_events = true
  }
  depends_on = [aws_s3_bucket_policy.p]
}

# The event data store was refused: CloudTrail Lake no longer accepts new customers.
