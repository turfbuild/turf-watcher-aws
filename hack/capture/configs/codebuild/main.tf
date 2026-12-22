resource "aws_iam_role" "r" {
  name = "twa-cap-codebuild"
  assume_role_policy = jsonencode({
    Version   = "2012-10-17"
    Statement = [{ Effect = "Allow", Principal = { Service = "codebuild.amazonaws.com" }, Action = "sts:AssumeRole" }]
  })
}

resource "aws_codebuild_project" "p" {
  name          = "twa-cap-project"
  description   = var.phase == 1 ? "one" : "two"
  service_role  = aws_iam_role.r.arn
  build_timeout = 5
  artifacts {
    type = "NO_ARTIFACTS"
  }
  environment {
    compute_type = "BUILD_GENERAL1_SMALL"
    image        = "aws/codebuild/amazonlinux-x86_64-standard:5.0"
    type         = "LINUX_CONTAINER"
  }
  source {
    type      = "NO_SOURCE"
    buildspec = "version: 0.2\nphases:\n  build:\n    commands:\n      - echo hi\n"
  }
}

resource "aws_codebuild_report_group" "g" {
  name = "twa-cap-reports"
  type = "TEST"
  export_config {
    type = "NO_EXPORT"
  }
  delete_reports = true
  tags           = { phase = tostring(var.phase) }
}

data "aws_caller_identity" "me" {}

resource "aws_codebuild_resource_policy" "rp" {
  resource_arn = aws_codebuild_report_group.g.arn
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Sid       = var.phase == 1 ? "one" : "two"
      Effect    = "Allow"
      Principal = { AWS = "arn:aws:iam::${data.aws_caller_identity.me.account_id}:root" }
      Action    = ["codebuild:BatchGetReportGroups"]
      Resource  = aws_codebuild_report_group.g.arn
    }]
  })
}
