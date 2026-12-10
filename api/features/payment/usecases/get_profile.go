package payment_usecases

import (
	"context"
)

type GetProfileOutput struct {
	HasPaymentMethod bool                  `json:"hasPaymentMethod"`
	Card             *GetProfileCardOutput `json:"card,omitempty"`
}

type GetProfileCardOutput struct {
	Brand    string `json:"brand"`
	Last4    string `json:"last4"`
	ExpMonth int64  `json:"expMonth"`
	ExpYear  int64  `json:"expYear"`
}

// GetProfile tells whether the customer has a saved card and, when they have, which one.
func (c *PaymentCase) GetProfile(ctx context.Context, userID string) (GetProfileOutput, error) {
	profile, err := c.profiles.GetByUserID(ctx, userID)
	if err != nil {
		return GetProfileOutput{}, err
	}

	if profile == nil || profile.ProviderPaymentMethodID == nil {
		return GetProfileOutput{HasPaymentMethod: false}, nil
	}

	card, err := c.payment.GetCard(ctx, *profile.ProviderPaymentMethodID)
	if err != nil {
		return GetProfileOutput{}, err
	}

	return GetProfileOutput{
		HasPaymentMethod: true,
		Card: &GetProfileCardOutput{
			Brand:    card.Brand,
			Last4:    card.Last4,
			ExpMonth: card.ExpMonth,
			ExpYear:  card.ExpYear,
		},
	}, nil
}
