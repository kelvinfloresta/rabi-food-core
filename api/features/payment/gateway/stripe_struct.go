package payment_gateway

import (
	"github.com/Rabi-IT/rabi-food-core/config"
	stripe "github.com/stripe/stripe-go/v82"
)

type StripePaymentGatewayAdapter struct {
	sc *stripe.Client
}

func NewStripe() PaymentGateway {
	stripe.EnableTelemetry = false
	// The client prints every error response whole, billing details included; the wide event already logs the
	// failure.
	stripe.DefaultLeveledLogger = &stripe.LeveledLogger{Level: stripe.LevelNull}

	return &StripePaymentGatewayAdapter{
		sc: stripe.NewClient(config.StripeSecretKey),
	}
}
