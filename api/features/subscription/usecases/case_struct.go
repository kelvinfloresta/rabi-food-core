package usecases

import (
	pc "github.com/Rabi-IT/rabi-food-core/features/product/usecases"
	g "github.com/Rabi-IT/rabi-food-core/features/subscription/gateway"
)

type SubscriptionCase struct {
	gateway     g.SubscriptionGateway
	productCase *pc.ProductCase
}

func New(gateway g.SubscriptionGateway, productCase *pc.ProductCase) *SubscriptionCase {
	return &SubscriptionCase{gateway, productCase}
}
