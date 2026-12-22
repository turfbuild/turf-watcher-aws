data "aws_vpc" "default" {
  default = true
}

data "aws_subnets" "default" {
  filter {
    name   = "default-for-az"
    values = ["true"]
  }
}

resource "aws_lb" "alb" {
  name               = "twa-cap-alb"
  load_balancer_type = "application"
  subnets            = data.aws_subnets.default.ids
  idle_timeout       = var.phase == 1 ? 60 : 120
}

resource "aws_lb_target_group" "tg" {
  name                 = "twa-cap-tg"
  port                 = 80
  protocol             = "HTTP"
  vpc_id               = data.aws_vpc.default.id
  deregistration_delay = var.phase == 1 ? 300 : 30
}

resource "aws_lb_listener" "l" {
  load_balancer_arn = aws_lb.alb.arn
  port              = 80
  protocol          = "HTTP"
  default_action {
    type = "fixed-response"
    fixed_response {
      content_type = "text/plain"
      status_code  = var.phase == 1 ? "200" : "404"
    }
  }
}

resource "aws_lb_listener_rule" "r" {
  listener_arn = aws_lb_listener.l.arn
  priority     = 10
  action {
    type             = "forward"
    target_group_arn = aws_lb_target_group.tg.arn
  }
  condition {
    path_pattern {
      values = [var.phase == 1 ? "/one" : "/two"]
    }
  }
}

resource "aws_elb" "classic" {
  name               = "twa-cap-clb"
  availability_zones = ["us-west-2a"]
  listener {
    instance_port     = 80
    instance_protocol = "http"
    lb_port           = 80
    lb_protocol       = "http"
  }
  idle_timeout = var.phase == 1 ? 60 : 120
}
