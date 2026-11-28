resource "aws_secretsmanager_secret" "db_password" {
  name = "rabi-food/db-password"
  # Deleted at once: the environment is destroyed and recreated, and a pending deletion blocks the name.
  recovery_window_in_days = 0
}

resource "aws_secretsmanager_secret_version" "db_password" {
  secret_id     = aws_secretsmanager_secret.db_password.id
  secret_string = var.db_password
}

resource "aws_secretsmanager_secret" "auth_secret" {
  name = "rabi-food/auth-secret"
  # Deleted at once: the environment is destroyed and recreated, and a pending deletion blocks the name.
  recovery_window_in_days = 0
}

resource "aws_secretsmanager_secret_version" "auth_secret" {
  secret_id     = aws_secretsmanager_secret.auth_secret.id
  secret_string = var.auth_secret
}

resource "aws_secretsmanager_secret" "grafana_token" {
  name = "rabi-food/grafana-token"
  # Deleted at once: the environment is destroyed and recreated, and a pending deletion blocks the name.
  recovery_window_in_days = 0
}

resource "aws_secretsmanager_secret_version" "grafana_token" {
  secret_id     = aws_secretsmanager_secret.grafana_token.id
  secret_string = var.grafana_token
}

resource "aws_secretsmanager_secret" "gotrue_service_key" {
  name = "rabi-food/gotrue-service-key"
  # Deleted at once: the environment is destroyed and recreated, and a pending deletion blocks the name.
  recovery_window_in_days = 0
}

resource "aws_secretsmanager_secret_version" "gotrue_service_key" {
  secret_id     = aws_secretsmanager_secret.gotrue_service_key.id
  secret_string = var.gotrue_service_key
}

resource "aws_secretsmanager_secret" "gotrue_db_url" {
  name = "rabi-food/gotrue-db-url"
  # Deleted at once: the environment is destroyed and recreated, and a pending deletion blocks the name.
  recovery_window_in_days = 0
}

resource "aws_secretsmanager_secret_version" "gotrue_db_url" {
  secret_id     = aws_secretsmanager_secret.gotrue_db_url.id
  secret_string = "postgres://${var.db_user}:${var.db_password}@${aws_db_instance.postgres.address}:5432/${var.db_name}?search_path=auth&sslmode=require"
}

resource "aws_secretsmanager_secret" "stripe_secret_key" {
  name = "rabi-food/stripe-secret-key"
  # Deleted at once: the environment is destroyed and recreated, and a pending deletion blocks the name.
  recovery_window_in_days = 0
}

resource "aws_secretsmanager_secret_version" "stripe_secret_key" {
  secret_id     = aws_secretsmanager_secret.stripe_secret_key.id
  secret_string = var.stripe_secret_key
}

resource "aws_secretsmanager_secret" "stripe_webhook_secret" {
  name = "rabi-food/stripe-webhook-secret"
  # Deleted at once: the environment is destroyed and recreated, and a pending deletion blocks the name.
  recovery_window_in_days = 0
}

resource "aws_secretsmanager_secret_version" "stripe_webhook_secret" {
  secret_id     = aws_secretsmanager_secret.stripe_webhook_secret.id
  secret_string = stripe_webhook_endpoint.subscription.secret
}

# Grafana reads the analytics views as this database user (created by `migrate up`, which receives this secret).
resource "aws_secretsmanager_secret" "grafana_reader_password" {
  name = "rabi-food/grafana-reader-password"
  # Deleted at once: the environment is destroyed and recreated, and a pending deletion blocks the name.
  recovery_window_in_days = 0
}

resource "aws_secretsmanager_secret_version" "grafana_reader_password" {
  secret_id     = aws_secretsmanager_secret.grafana_reader_password.id
  secret_string = var.grafana_reader_password
}

resource "aws_secretsmanager_secret" "grafana_pdc_token" {
  name = "rabi-food/grafana-pdc-token"
  # Deleted at once: the environment is destroyed and recreated, and a pending deletion blocks the name.
  recovery_window_in_days = 0
}

resource "aws_secretsmanager_secret_version" "grafana_pdc_token" {
  secret_id     = aws_secretsmanager_secret.grafana_pdc_token.id
  secret_string = grafana_cloud_private_data_source_connect_network_token.agent.token
}
