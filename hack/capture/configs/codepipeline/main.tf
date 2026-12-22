data "aws_caller_identity" "me" {}

resource "aws_s3_bucket" "b" {
  bucket        = "twa-cap-pipeline-${data.aws_caller_identity.me.account_id}"
  force_destroy = true
}

resource "aws_s3_bucket_versioning" "v" {
  bucket = aws_s3_bucket.b.id
  versioning_configuration {
    status = "Enabled"
  }
}

resource "aws_iam_role" "r" {
  name = "twa-cap-pipeline"
  assume_role_policy = jsonencode({
    Version   = "2012-10-17"
    Statement = [{ Effect = "Allow", Principal = { Service = "codepipeline.amazonaws.com" }, Action = "sts:AssumeRole" }]
  })
}

resource "aws_codepipeline" "p" {
  name          = "twa-cap-pipeline"
  role_arn      = aws_iam_role.r.arn
  pipeline_type = "V2"
  artifact_store {
    location = aws_s3_bucket.b.bucket
    type     = "S3"
  }
  stage {
    name = "Source"
    action {
      name             = "Source"
      category         = "Source"
      owner            = "AWS"
      provider         = "S3"
      version          = "1"
      output_artifacts = ["src"]
      configuration = {
        S3Bucket             = aws_s3_bucket.b.bucket
        S3ObjectKey          = "none.zip"
        PollForSourceChanges = "false"
      }
    }
  }
  stage {
    name = "Approve"
    action {
      name     = "Approve"
      category = "Approval"
      owner    = "AWS"
      provider = "Manual"
      version  = "1"
      configuration = {
        CustomData = var.phase == 1 ? "one" : "two"
      }
    }
  }
  depends_on = [aws_s3_bucket_versioning.v]
}
