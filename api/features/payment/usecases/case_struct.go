package payment_usecases

import (
	g "github.com/Rabi-IT/rabi-food-core/features/payment/gateway"
	subscription_usecases "github.com/Rabi-IT/rabi-food-core/features/subscription/usecases"
)

type PaymentCase struct {
	payment          g.PaymentGateway
	profiles         g.ProfileGateway
	subscriptionCase *subscription_usecases.SubscriptionCase
}

func New(
	payment g.PaymentGateway,
	profiles g.ProfileGateway,
	subscriptionCase *subscription_usecases.SubscriptionCase,
) *PaymentCase {
	return &PaymentCase{
		payment:          payment,
		profiles:         profiles,
		subscriptionCase: subscriptionCase,
	}
}
