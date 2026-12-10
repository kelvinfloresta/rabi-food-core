package payment_routes

import (
	payment_controller "github.com/Rabi-IT/rabi-food-core/features/payment/controller"
	"github.com/Rabi-IT/rabi-food-core/libs/http/middlewares"
	"github.com/gofiber/fiber/v2"
)

// Payment registers payment routes that do not require a JWT.
func Payment(app *fiber.App, c *payment_controller.PaymentController) {
	// Middlewares go on each route: the prefix mixes routes with different rules.
	route := app.Group("/payment")
	// Called by the payment provider, which sends no tenant: the metadata of the charge or of the card setup
	// identifies the subscription. Stripe has this path registered by infra/terraform/stripe.tf: change both
	// together.
	route.Post("/webhook/stripe", c.OnStripeEvent)
}

// PaymentProtected registers payment routes that require a valid JWT.
func PaymentProtected(app *fiber.App, c *payment_controller.PaymentController) {
	route := app.Group("/payment")
	route.Get("/profile", middlewares.RequireSelectedTenant, c.GetProfile)
	route.Post("/charge", middlewares.RequireSelectedTenant, c.Charge)
}
