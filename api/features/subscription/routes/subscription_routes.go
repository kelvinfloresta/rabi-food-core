package routes

import (
	"github.com/Rabi-IT/rabi-food-core/features/subscription/controller"
	"github.com/Rabi-IT/rabi-food-core/libs/http/middlewares"

	"github.com/gofiber/fiber/v2"
)

// Subscription registers subscription routes that do not require a JWT.
func Subscription(app *fiber.App, c *controller.SubscriptionController) {
	// Middlewares go on each route: the prefix mixes routes with different rules.
	route := app.Group("/subscription")
	route.Get("/config", middlewares.RequireSelectedTenant, c.GetConfig)
	// Called by the payment provider, which sends no tenant: the subscription in the charge's metadata identifies it.
	// Stripe has this path registered by infra/terraform/stripe.tf: change both together.
	route.Post("/webhook/stripe", c.OnStripeEvent)
}

// SubscriptionProtected registers subscription routes that require a valid JWT.
func SubscriptionProtected(app *fiber.App, c *controller.SubscriptionController) {
	route := app.Group("/subscription")
	route.Post("/", middlewares.RequireSelectedTenant, c.Create)
	route.Get("/", middlewares.RequireSelectedTenant, c.Paginate)
	route.Get("/:id", middlewares.RequireSelectedTenant, c.GetByID)
	route.Put("/config", middlewares.RequireTenantMember, c.UpsertConfig)

	backoffice := app.Group("/backoffice/subscription", middlewares.RequireBackoffice)
	backoffice.Get("/", c.BackofficePaginate)
}
