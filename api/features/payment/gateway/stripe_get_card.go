package payment_gateway

import (
	"context"
	"fmt"

	"github.com/Rabi-IT/rabi-food-core/libs/errs"
)

func (g *StripePaymentGatewayAdapter) GetCard(ctx context.Context, paymentMethodID string) (GetCardOutput, error) {
	paymentMethod, err := g.sc.V1PaymentMethods.Retrieve(ctx, paymentMethodID, nil)
	if err != nil {
		return GetCardOutput{}, fmt.Errorf("%w: %w", errs.ErrStripeCardReadFailed, safeError(err))
	}

	if paymentMethod.Card == nil {
		return GetCardOutput{}, nil
	}

	return GetCardOutput{
		Brand:    string(paymentMethod.Card.Brand),
		Last4:    paymentMethod.Card.Last4,
		ExpMonth: paymentMethod.Card.ExpMonth,
		ExpYear:  paymentMethod.Card.ExpYear,
	}, nil
}
