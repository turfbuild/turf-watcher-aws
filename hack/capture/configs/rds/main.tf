# A throwaway master password for both databases: TF_VAR_db_password=$(openssl rand -hex 16)
variable "db_password" {
  type      = string
  sensitive = true
}

data "aws_subnets" "default" {
  filter {
    name   = "default-for-az"
    values = ["true"]
  }
}

resource "aws_db_subnet_group" "s" {
  name        = "twa-cap-subnets"
  subnet_ids  = data.aws_subnets.default.ids
  description = var.phase == 1 ? "one" : "two"
}

resource "aws_db_parameter_group" "p" {
  name   = "twa-cap-params"
  family = "postgres16"
  parameter {
    name  = "log_min_duration_statement"
    value = var.phase == 1 ? "1000" : "2000"
  }
}

resource "aws_db_instance" "i" {
  identifier              = "twa-cap-db"
  engine                  = "postgres"
  engine_version          = "16"
  instance_class          = "db.t4g.micro"
  allocated_storage       = 20
  storage_type            = "gp2"
  username                = "twacap"
  password                = var.db_password
  db_subnet_group_name    = aws_db_subnet_group.s.name
  parameter_group_name    = aws_db_parameter_group.p.name
  skip_final_snapshot     = true
  backup_retention_period = var.phase == 1 ? 0 : 1
  apply_immediately       = true
  publicly_accessible     = false
}

resource "aws_rds_cluster" "c" {
  cluster_identifier      = "twa-cap-aurora"
  engine                  = "aurora-postgresql"
  engine_mode             = "provisioned"
  master_username         = "twacap"
  master_password         = var.db_password
  db_subnet_group_name    = aws_db_subnet_group.s.name
  skip_final_snapshot     = true
  apply_immediately       = true
  backup_retention_period = var.phase == 1 ? 1 : 2
  serverlessv2_scaling_configuration {
    min_capacity = 0
    max_capacity = 1
  }
}
