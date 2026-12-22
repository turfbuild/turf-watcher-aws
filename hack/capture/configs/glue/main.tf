resource "aws_glue_catalog_database" "d" {
  name = "twa_cap_db"
}

resource "aws_glue_catalog_table" "t" {
  database_name = aws_glue_catalog_database.d.name
  name          = "twa_cap_table"
  description   = var.phase == 1 ? "one" : "two"
  table_type    = "EXTERNAL_TABLE"
  storage_descriptor {
    location = "s3://twa-cap-nowhere/table/"
    columns {
      name = "id"
      type = "string"
    }
  }
}

resource "aws_glue_registry" "r" {
  registry_name = "twa-cap-registry"
  description   = var.phase == 1 ? "one" : "two"
}

resource "aws_glue_schema" "s" {
  schema_name       = "twa-cap-schema"
  registry_arn      = aws_glue_registry.r.arn
  data_format       = "AVRO"
  compatibility     = var.phase == 1 ? "NONE" : "BACKWARD"
  schema_definition = "{\"type\": \"record\", \"name\": \"r1\", \"fields\": [ {\"name\": \"f1\", \"type\": \"int\"}]}"
}

resource "aws_iam_role" "r" {
  name = "twa-cap-glue"
  assume_role_policy = jsonencode({
    Version   = "2012-10-17"
    Statement = [{ Effect = "Allow", Principal = { Service = "glue.amazonaws.com" }, Action = "sts:AssumeRole" }]
  })
}

resource "aws_glue_job" "j" {
  name     = "twa-cap-job"
  role_arn = aws_iam_role.r.arn
  timeout  = var.phase == 1 ? 10 : 20
  command {
    name            = "pythonshell"
    python_version  = "3.9"
    script_location = "s3://twa-cap-nowhere/job.py"
  }
  max_capacity = 0.0625
}
