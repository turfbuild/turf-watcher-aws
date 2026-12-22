resource "aws_dynamodb_table" "t" {
  name           = "twa-cap-aas"
  billing_mode   = "PROVISIONED"
  read_capacity  = 1
  write_capacity = 1
  hash_key       = "pk"
  attribute {
    name = "pk"
    type = "S"
  }
  lifecycle { ignore_changes = [read_capacity, write_capacity] }
}

resource "aws_appautoscaling_target" "r" {
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.t.name}"
  scalable_dimension = "dynamodb:table:ReadCapacityUnits"
  min_capacity       = 1
  max_capacity       = var.phase == 1 ? 2 : 3
}

resource "aws_appautoscaling_policy" "p" {
  name               = "twa-cap-read"
  policy_type        = "TargetTrackingScaling"
  service_namespace  = aws_appautoscaling_target.r.service_namespace
  resource_id        = aws_appautoscaling_target.r.resource_id
  scalable_dimension = aws_appautoscaling_target.r.scalable_dimension
  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "DynamoDBReadCapacityUtilization"
    }
    target_value = var.phase == 1 ? 70 : 60
  }
}

resource "aws_appautoscaling_scheduled_action" "s" {
  name               = "twa-cap-sched"
  service_namespace  = aws_appautoscaling_target.r.service_namespace
  resource_id        = aws_appautoscaling_target.r.resource_id
  scalable_dimension = aws_appautoscaling_target.r.scalable_dimension
  schedule           = "at(2030-01-01T00:00:00)"
  scalable_target_action {
    min_capacity = 1
    max_capacity = var.phase == 1 ? 2 : 3
  }
}
