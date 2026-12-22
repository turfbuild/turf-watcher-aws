resource "aws_wafv2_ip_set" "s" {
  name               = "twa-cap-ipset"
  scope              = "REGIONAL"
  ip_address_version = "IPV4"
  addresses          = var.phase == 1 ? ["192.0.2.0/24"] : ["192.0.2.0/24", "198.51.100.0/24"]
}

resource "aws_wafv2_web_acl" "a" {
  name  = "twa-cap-acl"
  scope = "REGIONAL"
  default_action {
    allow {}
  }
  visibility_config {
    cloudwatch_metrics_enabled = false
    metric_name                = "twa-cap-acl"
    sampled_requests_enabled   = false
  }
  lifecycle { ignore_changes = [rule] }
}

resource "aws_wafv2_web_acl_rule" "r" {
  name        = "twa-cap-rule"
  priority    = 1
  web_acl_arn = aws_wafv2_web_acl.a.arn
  action {
    dynamic "block" {
      for_each = var.phase == 1 ? [1] : []
      content {}
    }
    dynamic "count" {
      for_each = var.phase == 1 ? [] : [1]
      content {}
    }
  }
  statement {
    ip_set_reference_statement {
      arn = aws_wafv2_ip_set.s.arn
    }
  }
  visibility_config {
    cloudwatch_metrics_enabled = false
    metric_name                = "twa-cap-rule"
    sampled_requests_enabled   = false
  }
}
