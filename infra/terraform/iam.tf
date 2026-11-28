# Execution role: allows ECS to pull images from ECR and read secrets
resource "aws_iam_role" "ecs_execution" {
  name = "rabi-food-ecs-execution-role"

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Action    = "sts:AssumeRole"
      Effect    = "Allow"
      Principal = { Service = "ecs-tasks.amazonaws.com" }
    }]
  })
}

resource "aws_iam_role_policy_attachment" "ecs_execution_basic" {
  role       = aws_iam_role.ecs_execution.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AmazonECSTaskExecutionRolePolicy"
}

resource "aws_iam_role_policy" "ecs_execution_secrets" {
  name = "rabi-food-secrets-read"
  role = aws_iam_role.ecs_execution.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect = "Allow"
      Action = ["secretsmanager:GetSecretValue"]
      Resource = [
        aws_secretsmanager_secret.db_password.arn,
        aws_secretsmanager_secret.auth_secret.arn,
        aws_secretsmanager_secret.grafana_token.arn,
        aws_secretsmanager_secret.gotrue_service_key.arn,
        aws_secretsmanager_secret.gotrue_db_url.arn,
        aws_secretsmanager_secret.grafana_pdc_token.arn,
        aws_secretsmanager_secret.stripe_secret_key.arn,
        aws_secretsmanager_secret.stripe_webhook_secret.arn,
        aws_secretsmanager_secret.grafana_reader_password.arn,
      ]
    }]
  })
}

# EC2 instance role: allows ECS agent on EC2 to register and manage tasks
resource "aws_iam_role" "ecs_instance" {
  name = "rabi-food-ecs-instance-role"

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Action    = "sts:AssumeRole"
      Effect    = "Allow"
      Principal = { Service = "ec2.amazonaws.com" }
    }]
  })
}

resource "aws_iam_role_policy_attachment" "ecs_instance" {
  role       = aws_iam_role.ecs_instance.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AmazonEC2ContainerServiceforEC2Role"
}

resource "aws_iam_instance_profile" "ecs_instance" {
  name = "rabi-food-ecs-instance-profile"
  role = aws_iam_role.ecs_instance.name
}
