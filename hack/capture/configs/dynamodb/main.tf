resource "aws_dynamodb_table" "t" {
  name         = "twa-cap-table"
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "pk"
  attribute {
    name = "pk"
    type = "S"
  }
  attribute {
    name = "gk"
    type = "S"
  }
  global_secondary_index {
    name            = "twa-cap-gsi"
    hash_key        = "gk"
    projection_type = "KEYS_ONLY"
  }
  ttl {
    attribute_name = "expires"
    enabled        = var.phase == 2
  }
}

data "aws_caller_identity" "me" {}

resource "aws_dynamodb_resource_policy" "p" {
  resource_arn = aws_dynamodb_table.t.arn
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Sid       = var.phase == 1 ? "one" : "two"
      Effect    = "Allow"
      Principal = { AWS = "arn:aws:iam::${data.aws_caller_identity.me.account_id}:root" }
      Action    = "dynamodb:GetItem"
      Resource  = aws_dynamodb_table.t.arn
    }]
  })
}
