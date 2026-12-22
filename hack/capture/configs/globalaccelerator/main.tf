resource "aws_globalaccelerator_accelerator" "a" {
  name            = var.phase == 1 ? "twa-cap-ga" : "twa-cap-ga2"
  ip_address_type = "IPV4"
  enabled         = true
}

resource "aws_globalaccelerator_listener" "l" {
  accelerator_arn = aws_globalaccelerator_accelerator.a.arn
  protocol        = "TCP"
  port_range {
    from_port = var.phase == 1 ? 80 : 81
    to_port   = var.phase == 1 ? 80 : 81
  }
}

resource "aws_globalaccelerator_endpoint_group" "e" {
  listener_arn            = aws_globalaccelerator_listener.l.arn
  endpoint_group_region   = "us-west-2"
  health_check_port       = var.phase == 1 ? 80 : 81
  traffic_dial_percentage = 100
}

resource "aws_globalaccelerator_cross_account_attachment" "x" {
  name = var.phase == 1 ? "twa-cap-attach" : "twa-cap-attach2"
}
