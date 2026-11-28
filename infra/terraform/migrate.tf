# Schema migrations run inside the VPC as a one-off task from the release's image (deploy.yml), so the
# database stays private and its credentials never leave AWS.
resource "aws_cloudwatch_log_group" "migrate" {
  name              = "/ecs/rabi-food-migrate"
  retention_in_days = 30
}

resource "aws_ecs_task_definition" "migrate" {
  family                   = "rabi-food-migrate"
  network_mode             = "awsvpc"
  requires_compatibilities = ["EC2"]
  cpu                      = 256
  memory                   = 128
  execution_role_arn       = aws_iam_role.ecs_execution.arn

  container_definitions = jsonencode([
    {
      name      = "migrate"
      image     = "${aws_ecr_repository.api.repository_url}:latest"
      essential = true
      command   = ["./migrate", "up"]

      environment = [
        { name = "ENV", value = "production" },
        { name = "DATABASE_HOST", value = aws_db_instance.postgres.address },
        { name = "DATABASE_NAME", value = var.db_name },
        { name = "DATABASE_USER", value = var.db_user },
        { name = "DATABASE_PORT", value = "5432" },
      ]

      secrets = [
        { name = "DATABASE_PASSWORD", valueFrom = aws_secretsmanager_secret.db_password.arn },
        { name = "GRAFANA_READER_PASSWORD", valueFrom = aws_secretsmanager_secret.grafana_reader_password.arn },
      ]

      # A one-off task Alloy may never see running: its lines go to CloudWatch, where deploy.yml reads them.
      logConfiguration = {
        logDriver = "awslogs"
        options = {
          "awslogs-group"         = aws_cloudwatch_log_group.migrate.name
          "awslogs-region"        = var.aws_region
          "awslogs-stream-prefix" = "migrate"
        }
      }
    }
  ])

  # Releases register revisions with their own image, like the API's.
  lifecycle {
    ignore_changes = [container_definitions]
  }
}
