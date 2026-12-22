data "aws_ssm_parameter" "ami" {
  name = "/aws/service/ami-amazon-linux-latest/al2023-ami-kernel-default-arm64"
}

resource "aws_launch_template" "lt" {
  name          = "twa-cap-lt"
  image_id      = data.aws_ssm_parameter.ami.value
  instance_type = "t4g.nano"
}

resource "aws_autoscaling_group" "g" {
  name               = "twa-cap-asg"
  min_size           = 0
  max_size           = var.phase == 1 ? 0 : 1
  desired_capacity   = 0
  availability_zones = ["us-west-2a"]
  launch_template {
    id      = aws_launch_template.lt.id
    version = "$Latest"
  }
  tag {
    key                 = "twa-cap-asg-tag"
    value               = var.phase == 1 ? "one" : "two"
    propagate_at_launch = false
  }
}

resource "aws_autoscaling_policy" "p" {
  name                   = "twa-cap-policy"
  autoscaling_group_name = aws_autoscaling_group.g.name
  adjustment_type        = "ChangeInCapacity"
  scaling_adjustment     = var.phase == 1 ? 1 : 2
}

resource "aws_autoscaling_schedule" "s" {
  scheduled_action_name  = "twa-cap-schedule"
  autoscaling_group_name = aws_autoscaling_group.g.name
  recurrence             = var.phase == 1 ? "0 3 * * *" : "0 4 * * *"
  min_size               = 0
  max_size               = 0
  desired_capacity       = 0
}

resource "aws_autoscaling_lifecycle_hook" "h" {
  name                   = "twa-cap-hook"
  autoscaling_group_name = aws_autoscaling_group.g.name
  lifecycle_transition   = "autoscaling:EC2_INSTANCE_LAUNCHING"
  default_result         = "CONTINUE"
  heartbeat_timeout      = var.phase == 1 ? 300 : 600
}
