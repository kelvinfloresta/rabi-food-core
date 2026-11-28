data "aws_ssm_parameter" "ecs_ami" {
  name = "/aws/service/ecs/optimized-ami/amazon-linux-2/recommended/image_id"
}

resource "aws_ecs_cluster" "main" {
  name = "rabi-food"

  tags = { Name = "rabi-food-cluster" }
}

# The API and GoTrue log through Alloy now. Their groups stay in AWS for the revision still running until the
# next release, and expire under their retention.
removed {
  from = aws_cloudwatch_log_group.api
  lifecycle {
    destroy = false
  }
}

removed {
  from = aws_cloudwatch_log_group.gotrue
  lifecycle {
    destroy = false
  }
}

resource "aws_cloudwatch_log_group" "alloy" {
  name              = "/ecs/rabi-food-alloy"
  retention_in_days = 7
}

resource "aws_cloudwatch_log_group" "gotrue_migration" {
  name              = "/ecs/rabi-food-gotrue-migration"
  retention_in_days = 7
}

locals {
  # Written to Docker and shipped by Alloy (config.alloy), not to CloudWatch. "labels" puts the container name
  # in each line, so Alloy knows which service wrote it after the container is gone.
  docker_log_configuration = {
    logDriver = "json-file"
    options = {
      "max-size" = "10m"
      "max-file" = "3"
      "labels"   = "com.amazonaws.ecs.container-name"
    }
  }
}

resource "aws_ecs_task_definition" "api" {
  family                   = "rabi-food-api"
  network_mode             = "awsvpc"
  requires_compatibilities = ["EC2"]
  cpu                      = var.ecs_cpu
  memory                   = var.ecs_memory
  execution_role_arn       = aws_iam_role.ecs_execution.arn

  container_definitions = jsonencode([
    {
      name  = "api"
      image = "${aws_ecr_repository.api.repository_url}:latest"

      # Alloy starts first and, in reverse order, stops last, so it can read the final lines of a crash.
      # START, not HEALTHY: a broken Alloy must never keep the API from starting.
      dependsOn = [
        { containerName = "alloy", condition = "START" },
      ]

      portMappings = [{
        containerPort = var.api_port
        protocol      = "tcp"
      }]

      environment = [
        { name = "ENV", value = "production" },
        { name = "API_PORT", value = tostring(var.api_port) },
        { name = "DATABASE_HOST", value = aws_db_instance.postgres.address },
        { name = "DATABASE_NAME", value = var.db_name },
        { name = "DATABASE_USER", value = var.db_user },
        { name = "DATABASE_PORT", value = "5432" },
        # GoTrue runs as a sidecar — reachable only on localhost within the task
        { name = "GOTRUE_URL", value = "http://localhost:9999" },
      ]

      secrets = [
        { name = "DATABASE_PASSWORD", valueFrom = aws_secretsmanager_secret.db_password.arn },
        { name = "AUTH_SECRET", valueFrom = aws_secretsmanager_secret.auth_secret.arn },
        { name = "GOTRUE_SERVICE_KEY", valueFrom = aws_secretsmanager_secret.gotrue_service_key.arn },
        { name = "STRIPE_SECRET_KEY", valueFrom = aws_secretsmanager_secret.stripe_secret_key.arn },
        { name = "STRIPE_WEBHOOK_SECRET", valueFrom = aws_secretsmanager_secret.stripe_webhook_secret.arn },
      ]

      logConfiguration = local.docker_log_configuration
    },
    {
      name      = "gotrue-migration"
      image     = "postgres:18.3"
      essential = false

      command = ["sh", file("${path.module}/../api/gotrue/migration.sh")]

      environment = [
        { name = "DATABASE_HOST", value = aws_db_instance.postgres.address },
        { name = "DATABASE_PORT", value = "5432" },
        { name = "DATABASE_USER", value = var.db_user },
        { name = "DATABASE_NAME", value = var.db_name },
      ]

      secrets = [
        { name = "PGPASSWORD", valueFrom = aws_secretsmanager_secret.db_password.arn },
      ]

      logConfiguration = {
        logDriver = "awslogs"
        options = {
          "awslogs-group"         = aws_cloudwatch_log_group.gotrue_migration.name
          "awslogs-region"        = var.aws_region
          "awslogs-stream-prefix" = "ecs"
        }
      }
    },
    {
      name      = "gotrue"
      image     = "supabase/gotrue:v2.189.0-rc.13"
      essential = true

      dependsOn = [
        { containerName = "gotrue-migration", condition = "SUCCESS" },
        { containerName = "alloy", condition = "START" },
      ]

      # No portMappings — GoTrue is not publicly reachable, only via localhost within the task
      environment = [
        { name = "GOTRUE_API_HOST", value = "0.0.0.0" },
        { name = "GOTRUE_API_PORT", value = "9999" },
        { name = "API_EXTERNAL_URL", value = "http://localhost:9999" },
        { name = "GOTRUE_DB_DRIVER", value = "postgres" },
        { name = "GOTRUE_DB_NAMESPACE", value = "auth" },
        { name = "GOTRUE_JWT_EXP", value = "3600" },
        { name = "GOTRUE_DISABLE_SIGNUP", value = "true" },
        { name = "GOTRUE_MAILER_AUTOCONFIRM", value = "true" },
        { name = "GOTRUE_SITE_URL", value = "https://${var.domain_name}" },
        { name = "GOTRUE_LOG_LEVEL", value = "info" },
      ]

      secrets = [
        { name = "GOTRUE_JWT_SECRET", valueFrom = aws_secretsmanager_secret.auth_secret.arn },
        { name = "GOTRUE_DB_DATABASE_URL", valueFrom = aws_secretsmanager_secret.gotrue_db_url.arn },
        { name = "GOTRUE_OPERATOR_TOKEN", valueFrom = aws_secretsmanager_secret.gotrue_service_key.arn },
      ]

      logConfiguration = local.docker_log_configuration
    },
    {
      name      = "alloy"
      image     = "grafana/alloy:v1.14.0"
      essential = false

      entryPoint = ["/bin/sh", "-c"]
      command    = ["printf '%s' \"$ALLOY_CONFIG\" > /tmp/config.alloy && exec /bin/alloy run --storage.path=/var/lib/alloy/data /tmp/config.alloy"]

      environment = [
        { name = "ALLOY_CONFIG", value = file("${path.module}/../monitoring/config.alloy") },
        { name = "ENVIRONMENT", value = "production" },
        { name = "LOG_SERVICES", value = "api|gotrue|pdc-agent" },
        { name = "API_METRICS_TARGET", value = "localhost:${var.api_port}" },
        { name = "GRAFANA_LOKI_URL", value = "${data.grafana_cloud_stack.main.logs_url}/loki/api/v1/push" },
        { name = "GRAFANA_LOKI_USER_ID", value = tostring(data.grafana_cloud_stack.main.logs_user_id) },
        { name = "GRAFANA_PROMETHEUS_URL", value = data.grafana_cloud_stack.main.prometheus_remote_write_endpoint },
        { name = "GRAFANA_PROMETHEUS_INSTANCE_ID", value = tostring(data.grafana_cloud_stack.main.prometheus_user_id) },
      ]

      # Alloy reads the files where Docker keeps the containers' stdout; its read position survives restarts.
      mountPoints = [
        { sourceVolume = "docker_containers", containerPath = "/var/lib/docker/containers", readOnly = true },
        { sourceVolume = "alloy_data", containerPath = "/var/lib/alloy" },
      ]

      secrets = [
        { name = "GRAFANA_TOKEN", valueFrom = aws_secretsmanager_secret.grafana_token.arn },
      ]

      logConfiguration = {
        logDriver = "awslogs"
        options = {
          "awslogs-group"         = aws_cloudwatch_log_group.alloy.name
          "awslogs-region"        = var.aws_region
          "awslogs-stream-prefix" = "ecs"
        }
      }
    },
    {
      # Opens Grafana Cloud's tunnel to the private database for the platform dashboards (grafana.tf).
      name      = "pdc-agent"
      image     = "grafana/pdc-agent:0.0.69"
      essential = false

      entryPoint = ["/bin/sh", "-c"]
      command    = ["exec /usr/bin/pdc -token \"$GCLOUD_PDC_SIGNING_TOKEN\" -cluster \"$GCLOUD_PDC_CLUSTER\" -gcloud-hosted-grafana-id \"$GCLOUD_HOSTED_GRAFANA_ID\""]

      environment = [
        { name = "GCLOUD_PDC_CLUSTER", value = data.grafana_cloud_stack.main.cluster_slug },
        { name = "GCLOUD_HOSTED_GRAFANA_ID", value = tostring(data.grafana_cloud_stack.main.id) },
      ]

      secrets = [
        { name = "GCLOUD_PDC_SIGNING_TOKEN", valueFrom = aws_secretsmanager_secret.grafana_pdc_token.arn },
      ]

      logConfiguration = local.docker_log_configuration
    }
  ])

  volume {
    name      = "docker_containers"
    host_path = "/var/lib/docker/containers"
  }

  volume {
    name      = "alloy_data"
    host_path = "/var/lib/alloy"
  }

  # Releases register new revisions from the live one (deploy.yml), so a change here needs
  # terraform apply -replace=aws_ecs_task_definition.api. A change to config.alloy triggers it by itself.
  lifecycle {
    ignore_changes       = [container_definitions]
    replace_triggered_by = [terraform_data.alloy_config]
  }
}

resource "terraform_data" "alloy_config" {
  input = filesha256("${path.module}/../monitoring/config.alloy")
}

resource "aws_ecs_service" "api" {
  name            = "rabi-food-api"
  cluster         = aws_ecs_cluster.main.id
  task_definition = aws_ecs_task_definition.api.arn
  desired_count   = 1

  capacity_provider_strategy {
    capacity_provider = aws_ecs_capacity_provider.ec2.name
    weight            = 1
  }

  network_configuration {
    subnets         = [aws_subnet.public_a.id, aws_subnet.public_b.id]
    security_groups = [aws_security_group.ecs_tasks.id]
  }

  load_balancer {
    target_group_arn = aws_lb_target_group.api.arn
    container_name   = "api"
    container_port   = var.api_port
  }

  depends_on = [aws_lb_listener.http_redirect, aws_ecs_capacity_provider.ec2]

  lifecycle {
    ignore_changes = [task_definition, desired_count]
  }
}

resource "aws_launch_template" "ecs_instance" {
  name_prefix   = "rabi-food-ecs-"
  image_id      = data.aws_ssm_parameter.ecs_ami.value
  instance_type = var.ec2_instance_type

  iam_instance_profile {
    name = aws_iam_instance_profile.ecs_instance.name
  }

  # Out of CPU credits the instance drops to its baseline instead of billing the surplus: a fixed cost.
  credit_specification {
    cpu_credits = "standard"
  }

  network_interfaces {
    associate_public_ip_address = true
    security_groups             = [aws_security_group.ecs_tasks.id]
  }

  user_data = base64encode("#!/bin/bash\necho ECS_CLUSTER=${aws_ecs_cluster.main.name} >> /etc/ecs/ecs.config\n")

  tag_specifications {
    resource_type = "instance"
    tags          = { Name = "rabi-food-ecs-instance" }
  }
}

resource "aws_autoscaling_group" "ecs" {
  name                = "rabi-food-ecs-asg"
  min_size            = 1
  max_size            = 1
  desired_capacity    = 1
  vpc_zone_identifier = [aws_subnet.public_a.id, aws_subnet.public_b.id]

  launch_template {
    id      = aws_launch_template.ecs_instance.id
    version = "$Latest"
  }

  tag {
    key                 = "AmazonECSManaged"
    value               = "true"
    propagate_at_launch = true
  }
}

resource "aws_ecs_capacity_provider" "ec2" {
  name = "rabi-food-ec2"

  auto_scaling_group_provider {
    auto_scaling_group_arn = aws_autoscaling_group.ecs.arn

    managed_scaling {
      status          = "ENABLED"
      target_capacity = 100
    }
  }
}

resource "aws_ecs_cluster_capacity_providers" "main" {
  cluster_name       = aws_ecs_cluster.main.name
  capacity_providers = [aws_ecs_capacity_provider.ec2.name]

  default_capacity_provider_strategy {
    capacity_provider = aws_ecs_capacity_provider.ec2.name
    weight            = 1
  }
}
