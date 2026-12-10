resource "stripe_webhook_endpoint" "subscription" {
  url = "https://${var.domain_name}/payment/webhook/stripe"

  enabled_events = [
    "payment_intent.succeeded",
    "payment_intent.payment_failed",
    # A card the client finishes setting up after the bank's authentication: its charge is queued then.
    "setup_intent.succeeded",
  ]

  description = "Subscription payment events"
}
