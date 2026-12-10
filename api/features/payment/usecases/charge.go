package payment_usecases

import (
	"context"
	"errors"
	"fmt"
	"time"

	g "github.com/Rabi-IT/rabi-food-core/features/payment/gateway"
	"github.com/Rabi-IT/rabi-food-core/features/subscription"
	subscription_gateway "github.com/Rabi-IT/rabi-food-core/features/subscription/gateway"
	subscription_usecases "github.com/Rabi-IT/rabi-food-core/features/subscription/usecases"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"
	"github.com/Rabi-IT/rabi-food-core/libs/logger"
)

const statusRequiresAction = "requires_action"

type ChargeInput struct {
	SubscriptionID string
	UserID         string
	UserEmail      string
	UserName       string
	TenantID       string
	PaymentToken   string // empty → the saved card
}

type ChargeOutput struct {
	RequiresAction bool
	ClientSecret   string
}

// Charge takes the customer's card for one of their subscriptions and puts it in the charge queue, which charges
// it without the customer (ChargeQueued). A new card is set up first, with the bank's authentication when it asks
// for it: then the client finishes the authentication, and the webhook of the setup queues the charge
// (OnCardSetUp). Why a queue: docs/decisions/016-charge-queue-after-card-setup.md.
func (c *PaymentCase) Charge(ctx context.Context, input ChargeInput) (ChargeOutput, error) {
	wd := logger.GetWideEvent(ctx)
	wd.SetSubscriptionID(input.SubscriptionID)

	subscriptionToPay, err := c.subscriptionCase.GetByID(ctx, subscription_gateway.GetByIDFilter{
		ID:       input.SubscriptionID,
		UserID:   input.UserID,
		TenantID: input.TenantID,
	})
	if err != nil {
		return ChargeOutput{}, err
	}

	if subscriptionToPay == nil {
		return ChargeOutput{}, errs.ErrSubscriptionNotFound
	}

	// A repeated request (a double click, a retry after the webhook) gets the answer of the first one: the
	// subscription is paid. Nothing is charged again.
	if subscriptionToPay.Status == subscription.StatusActive {
		wd.MarkPaymentIdempotent()

		return ChargeOutput{}, nil
	}

	if subscriptionToPay.Status != subscription.StatusPendingPayment {
		return ChargeOutput{}, fmt.Errorf("%w: status %s", errs.ErrSubscriptionNotPayable, subscriptionToPay.Status)
	}

	if input.PaymentToken == "" {
		err = c.requireSavedCard(ctx, input.UserID)
	} else {
		var setup g.SetUpCardOutput
		setup, err = c.setUpCard(ctx, input)
		if err == nil && setup.Status == statusRequiresAction {
			return ChargeOutput{RequiresAction: true, ClientSecret: setup.ClientSecret}, errs.ErrPaymentRequiresAction
		}
	}
	if err != nil {
		return ChargeOutput{}, err
	}

	return ChargeOutput{}, c.subscriptionCase.QueueCharge(ctx, subscription_usecases.QueueChargeInput{
		SubscriptionID: input.SubscriptionID,
		Now:            time.Now().UTC(),
	})
}

func (c *PaymentCase) requireSavedCard(ctx context.Context, userID string) error {
	logger.GetWideEvent(ctx).TrackCharge("saved_card", "", false)

	profile, err := c.profiles.GetByUserID(ctx, userID)
	if err != nil {
		return err
	}

	if profile == nil || profile.ProviderPaymentMethodID == nil {
		return errs.ErrNoPaymentMethod
	}

	return nil
}

func (c *PaymentCase) setUpCard(ctx context.Context, input ChargeInput) (g.SetUpCardOutput, error) {
	wd := logger.GetWideEvent(ctx)

	customerID, err := c.ensureCustomer(ctx, input)
	if err != nil {
		return g.SetUpCardOutput{}, err
	}

	setup, err := c.payment.SetUpCard(ctx, g.SetUpCardInput{
		CustomerID:     customerID,
		PaymentToken:   input.PaymentToken,
		SubscriptionID: input.SubscriptionID,
		UserID:         input.UserID,
	})
	if errors.Is(err, errs.ErrPaymentDeclined) {
		wd.TrackCharge("token", "declined", false)

		return g.SetUpCardOutput{}, err
	}
	if err != nil {
		return g.SetUpCardOutput{}, err
	}

	wd.TrackCharge("token", setup.Status, setup.Status == statusRequiresAction)
	if setup.Status == statusRequiresAction {
		// The card is recorded by the webhook of the setup, once the client finishes it (OnCardSetUp).
		return setup, nil
	}

	err = c.profiles.Upsert(ctx, g.UpsertInput{
		UserID:                  input.UserID,
		ProviderPaymentMethodID: &setup.PaymentMethodID,
	})
	if err != nil {
		return g.SetUpCardOutput{}, err
	}

	return setup, nil
}

// ensureCustomer returns the user's customer at the provider, creating it on their first card.
func (c *PaymentCase) ensureCustomer(ctx context.Context, input ChargeInput) (string, error) {
	profile, err := c.profiles.GetByUserID(ctx, input.UserID)
	if err != nil {
		return "", err
	}

	if profile != nil && profile.ProviderCustomerID != nil {
		return *profile.ProviderCustomerID, nil
	}

	customerID, err := c.payment.CreateCustomer(ctx, g.CreateCustomerInput{
		UserID:    input.UserID,
		UserEmail: input.UserEmail,
		UserName:  input.UserName,
	})
	if err != nil {
		return "", err
	}

	// The provider returns the same customer for a day if this fails and the customer retries.
	err = c.profiles.Upsert(ctx, g.UpsertInput{UserID: input.UserID, ProviderCustomerID: &customerID})
	if err != nil {
		return "", err
	}

	return customerID, nil
}
