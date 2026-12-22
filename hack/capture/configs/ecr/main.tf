resource "aws_ecr_repository" "r" {
  name                 = "twa-cap-repo"
  image_tag_mutability = var.phase == 1 ? "MUTABLE" : "IMMUTABLE"
  force_delete         = true
}

resource "aws_ecr_lifecycle_policy" "l" {
  repository = aws_ecr_repository.r.name
  policy = jsonencode({
    rules = [{
      rulePriority = 1
      selection    = { tagStatus = "untagged", countType = "imageCountMoreThan", countNumber = var.phase == 1 ? 5 : 6 }
      action       = { type = "expire" }
    }]
  })
}

data "aws_caller_identity" "me" {}

resource "aws_ecr_repository_policy" "p" {
  repository = aws_ecr_repository.r.name
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Sid       = var.phase == 1 ? "one" : "two"
      Effect    = "Allow"
      Principal = { AWS = "arn:aws:iam::${data.aws_caller_identity.me.account_id}:root" }
      Action    = ["ecr:BatchGetImage"]
    }]
  })
}
