data "aws_caller_identity" "me" {}

resource "aws_efs_file_system" "fs" {
  creation_token  = "twa-cap-efs"
  throughput_mode = var.phase == 1 ? "bursting" : "elastic"
  lifecycle_policy {
    transition_to_ia = var.phase == 1 ? "AFTER_30_DAYS" : "AFTER_60_DAYS"
  }
  protection {
    replication_overwrite = var.phase == 1 ? "ENABLED" : "DISABLED"
  }
  tags = { Name = "twa-cap-efs" }
}

resource "aws_efs_access_point" "ap" {
  file_system_id = aws_efs_file_system.fs.id
  posix_user {
    uid = 1000
    gid = 1000
  }
  tags = { Name = "twa-cap-ap", phase = tostring(var.phase) }
}

resource "aws_efs_backup_policy" "b" {
  file_system_id = aws_efs_file_system.fs.id
  backup_policy {
    status = "DISABLED"
  }
}

resource "aws_efs_file_system_policy" "p" {
  file_system_id = aws_efs_file_system.fs.id
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Sid       = var.phase == 1 ? "one" : "two"
      Effect    = "Allow"
      Principal = { AWS = "arn:aws:iam::${data.aws_caller_identity.me.account_id}:root" }
      Action    = "elasticfilesystem:ClientMount"
      Resource  = aws_efs_file_system.fs.arn
    }]
  })
}
