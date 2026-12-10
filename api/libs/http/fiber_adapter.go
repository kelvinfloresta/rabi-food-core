package http

import (
	"fmt"

	"github.com/Rabi-IT/rabi-food-core/config"
	auth_controller "github.com/Rabi-IT/rabi-food-core/features/auth/controller"
	category_controller "github.com/Rabi-IT/rabi-food-core/features/category/controller"
	order_controller "github.com/Rabi-IT/rabi-food-core/features/order/controller"
	payment_controller "github.com/Rabi-IT/rabi-food-core/features/payment/controller"
	product_controller "github.com/Rabi-IT/rabi-food-core/features/product/controller"
	subscription_controller "github.com/Rabi-IT/rabi-food-core/features/subscription/controller"
	tenant_controller "github.com/Rabi-IT/rabi-food-core/features/tenant/controller"

	auth_routes "github.com/Rabi-IT/rabi-food-core/features/auth/routes"
	category_routes "github.com/Rabi-IT/rabi-food-core/features/category/routes"
	order_routes "github.com/Rabi-IT/rabi-food-core/features/order/routes"
	payment_routes "github.com/Rabi-IT/rabi-food-core/features/payment/routes"
	product_routes "github.com/Rabi-IT/rabi-food-core/features/product/routes"
	subscription_routes "github.com/Rabi-IT/rabi-food-core/features/subscription/routes"
	tenant_routes "github.com/Rabi-IT/rabi-food-core/features/tenant/routes"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"
	"github.com/Rabi-IT/rabi-food-core/libs/http/middlewares"

	fiberprometheus "github.com/ansrivas/fiberprometheus/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/prometheus/client_golang/prometheus"

	jwtware "github.com/gofiber/contrib/jwt"
)

type fiberAdapter struct {
	port string
	api  *fiber.App
}

func New(
	port string,
	authController *auth_controller.AuthController,
	tenantController *tenant_controller.TenantController,
	productController *product_controller.ProductController,
	categoryController *category_controller.CategoryController,
	orderController *order_controller.OrderController,
	subscriptionController *subscription_controller.SubscriptionController,
	paymentController *payment_controller.PaymentController,
	healthCheck *HealthCheck,
	metricsRegistry *prometheus.Registry,
) HTTPServer {
	api := fiber.New(fiber.Config{
		Immutable:    true,
		ErrorHandler: middlewares.ErrorHandler,
		ReadTimeout:  config.RequestTimeout,
		WriteTimeout: config.RequestTimeout,
		IdleTimeout:  config.IdleTimeout,
	})

	jwtMiddleware := jwtware.New(jwtware.Config{
		SigningKey: jwtware.SigningKey{Key: []byte(config.AuthSecret)},
		// Every token failure (missing, malformed or invalid) is a 401 in the API's error format.
		// jwtware's default handler means to return 400 for a missing token and plain text for both.
		ErrorHandler: func(_ *fiber.Ctx, err error) error {
			return fmt.Errorf("%w: %w", errs.ErrInvalidToken, err)
		},
	})

	prom := fiberprometheus.NewWithRegistry(metricsRegistry, serviceName, "http", "", nil)
	prom.RegisterAt(api, "/metrics")

	// Requested by the AWS load balancer to decide whether this instance receives traffic, so the
	// path must match health_check.path in infra/terraform/alb.tf. Registered before the
	// middlewares, which never run for it: probes are not logged, counted in metrics or subject to CORS.
	api.Get("/health", healthCheck.Handle)

	api.
		Use(cors.New()).
		Use(requestid.New()).
		// Requests to unregistered paths are not counted, by design.
		Use(prom.Middleware).
		// Right after the metrics middleware, so metrics count the status the client receives instead of a
		// 500 for every error that is not a *fiber.Error.
		Use(middlewares.RespondError).
		Use(middlewares.Logging()).
		Use(middlewares.Recover).
		Use(middlewares.Deadline(config.RequestTimeout))

	if !config.Env.IsProduction() {
		api.Static("/docs", "./libs/docs")
	}

	api.Static("/templates", "./libs/templates")

	// Public routes — no JWT required
	auth_routes.Auth(api, authController)
	tenant_routes.Tenant(api, tenantController)
	product_routes.Product(api, productController)
	category_routes.Category(api, categoryController)
	subscription_routes.Subscription(api, subscriptionController)
	payment_routes.Payment(api, paymentController)

	// Protected routes — JWT required
	api.
		Use(jwtMiddleware).
		Use(middlewares.Session)

	auth_routes.AuthProtected(api, authController)
	tenant_routes.TenantProtected(api, tenantController)
	product_routes.ProductProtected(api, productController)
	category_routes.CategoryProtected(api, categoryController)
	order_routes.OrderProtected(api, orderController)
	subscription_routes.SubscriptionProtected(api, subscriptionController)
	payment_routes.PaymentProtected(api, paymentController)

	return &fiberAdapter{
		api:  api,
		port: port,
	}
}

func (f *fiberAdapter) Start() error {
	return f.api.Listen(":" + f.port)
}

func (f *fiberAdapter) Stop() error {
	return f.api.Shutdown()
}
