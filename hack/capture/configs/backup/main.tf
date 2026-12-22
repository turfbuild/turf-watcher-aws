resource "aws_backup_vault" "v" {
  name          = "twa-cap-vault"
  force_destroy = true
}

resource "aws_backup_plan" "p" {
  name = "twa-cap-plan"
  rule {
    rule_name         = "twa-cap-rule"
    target_vault_name = aws_backup_vault.v.name
    schedule          = "cron(0 12 1 1 ? *)"
    lifecycle {
      delete_after = var.phase == 1 ? 7 : 14
    }
  }
}

resource "aws_iam_role" "r" {
  name = "twa-cap-backup"
  assume_role_policy = jsonencode({
    Version   = "2012-10-17"
    Statement = [{ Effect = "Allow", Principal = { Service = "backup.amazonaws.com" }, Action = "sts:AssumeRole" }]
  })
}

resource "aws_backup_selection" "s" {
  name         = "twa-cap-selection"
  plan_id      = aws_backup_plan.p.id
  iam_role_arn = aws_iam_role.r.arn
  depends_on   = [aws_iam_role_policy_attachment.r]
  selection_tag {
    type  = "STRINGEQUALS"
    key   = "twa-cap-backup-none"
    value = var.phase == 1 ? "one" : "two"
  }
}

resource "aws_iam_role_policy_attachment" "r" {
  role       = aws_iam_role.r.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSBackupServiceRolePolicyForBackup"
}
