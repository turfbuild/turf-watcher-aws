data "aws_vpc" "default" { default = true }
data "aws_subnets" "default" {
  filter {
    name   = "vpc-id"
    values = [data.aws_vpc.default.id]
  }
  filter {
    name   = "default-for-az"
    values = ["true"]
  }
}

resource "aws_security_group" "sg" {
  name   = "twa-cap-batch"
  vpc_id = data.aws_vpc.default.id
}

resource "aws_batch_compute_environment" "ce" {
  name = "twa-cap-ce"
  type = "MANAGED"
  compute_resources {
    type               = "FARGATE"
    max_vcpus          = 1
    subnets            = slice(sort(data.aws_subnets.default.ids), 0, 1)
    security_group_ids = [aws_security_group.sg.id]
  }
}

resource "aws_batch_job_queue" "q" {
  name     = "twa-cap-queue"
  state    = "ENABLED"
  priority = var.phase == 1 ? 1 : 2
  compute_environment_order {
    order               = 1
    compute_environment = aws_batch_compute_environment.ce.arn
  }
}

resource "aws_iam_role" "exec" {
  name = "twa-cap-batch-exec"
  assume_role_policy = jsonencode({
    Version   = "2012-10-17"
    Statement = [{ Effect = "Allow", Principal = { Service = "ecs-tasks.amazonaws.com" }, Action = "sts:AssumeRole" }]
  })
}

resource "aws_batch_job_definition" "d" {
  name                  = "twa-cap-jobdef"
  type                  = "container"
  platform_capabilities = ["FARGATE"]
  container_properties = jsonencode({
    image            = "public.ecr.aws/docker/library/busybox:latest"
    command          = ["echo", var.phase == 1 ? "one" : "two"]
    executionRoleArn = aws_iam_role.exec.arn
    resourceRequirements = [
      { type = "VCPU", value = "0.25" },
      { type = "MEMORY", value = "512" },
    ]
  })
}
