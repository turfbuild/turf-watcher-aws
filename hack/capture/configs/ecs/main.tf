data "aws_subnets" "default" {
  filter {
    name   = "default-for-az"
    values = ["true"]
  }
}

resource "aws_ecs_cluster" "c" {
  name = "twa-cap-cluster"
  setting {
    name  = "containerInsights"
    value = var.phase == 1 ? "disabled" : "enabled"
  }
}

resource "aws_ecs_task_definition" "t" {
  family                   = "twa-cap-task"
  requires_compatibilities = ["FARGATE"]
  network_mode             = "awsvpc"
  cpu                      = 256
  memory                   = 512
  container_definitions = jsonencode([{
    name        = "app"
    image       = "public.ecr.aws/docker/library/busybox:latest"
    essential   = true
    command     = ["sleep", "3600"]
    environment = [{ name = "PHASE", value = tostring(var.phase) }]
  }])
}

resource "aws_ecs_service" "s" {
  name            = "twa-cap-svc"
  cluster         = aws_ecs_cluster.c.id
  task_definition = aws_ecs_task_definition.t.arn
  desired_count   = 0
  launch_type     = "FARGATE"
  network_configuration {
    subnets          = data.aws_subnets.default.ids
    assign_public_ip = true
  }
}
