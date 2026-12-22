resource "aws_ec2_managed_prefix_list" "a" {
  name           = "twa-cap-pl-a"
  address_family = "IPv4"
  max_entries    = 1
}

resource "aws_ec2_managed_prefix_list" "b" {
  name           = "twa-cap-pl-b"
  address_family = "IPv4"
  max_entries    = 1
}

# Prefix lists are shared only within an organization; report groups outside it too.
resource "aws_codebuild_report_group" "a" {
  name = "twa-cap-ram-a"
  type = "TEST"
  export_config {
    type = "NO_EXPORT"
  }
}

resource "aws_codebuild_report_group" "b" {
  name = "twa-cap-ram-b"
  type = "TEST"
  export_config {
    type = "NO_EXPORT"
  }
}

resource "aws_ram_resource_share" "one" {
  name                      = "twa-cap-share-one"
  allow_external_principals = true
}

resource "aws_ram_resource_association" "a" {
  resource_arn       = var.phase == 1 ? aws_codebuild_report_group.a.arn : aws_codebuild_report_group.b.arn
  resource_share_arn = aws_ram_resource_share.one.arn
}

resource "aws_ram_resource_share" "two" {
  name                      = "twa-cap-share-two"
  allow_external_principals = true
}

resource "aws_ram_resource_share_associations_exclusive" "x" {
  resource_share_arn = aws_ram_resource_share.two.arn
  resource_arns      = var.phase == 1 ? [aws_codebuild_report_group.a.arn] : [aws_codebuild_report_group.a.arn, aws_codebuild_report_group.b.arn]
}

resource "aws_ram_permission" "p" {
  name          = "twa-cap-permission"
  resource_type = "backup:BackupVault"
  policy_template = jsonencode({
    Effect = "Allow"
    Action = var.phase == 1 ? ["backup:DescribeBackupVault"] : ["backup:DescribeBackupVault", "backup:ListRecoveryPointsByBackupVault"]
  })
}
