package payment_controller

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/Rabi-IT/rabi-food-core/config"
	payment_usecases "github.com/Rabi-IT/rabi-food-core/features/payment/usecases"
	subscription_usecases "github.com/Rabi-IT/rabi-food-core/features/subscription/usecases"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"
	"github.com/Rabi-IT/rabi-food-core/libs/logger"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	stripe "github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/webhook"
)

const stripeProvider = "stripe"

// OnStripeEvent handles every event Stripe sends. The events it needs are enabled in
// infra/terraform/stripe.tf: change both together.
func (c *PaymentController) OnStripeEvent(ctx *fiber.Ctx) error {
	uctx := ctx.UserContext()
	wd := logger.GetWideEvent(uctx)
	wd.Event = "payment-stripe-event"

	event, err := webhook.ConstructEvent(ctx.Body(), ctx.Get("Stripe-Signature"), config.StripeWebhookSecret)
	if err != nil {
		return fmt.Errorf("%w: %w", errs.ErrInvalidWebhookSignature, err)
	}

	// Without a tag: Stripe has hundreds of event types, and the others are answered 200 below, as Stripe requires
	// for the types it sends but nobody handles (otherwise it retries them indefinitely).
	switch {
	case event.Type == stripe.EventTypePaymentIntentSucceeded:
		wd.Event = "subscription-payment-received"
		err = c.onPaymentSucceeded(uctx, event)
	case event.Type == stripe.EventTypeSetupIntentSucceeded:
		wd.Event = "payment-card-set-up"
		err = c.onCardSetUp(uctx, event)
	}
	if err != nil {
		return err
	}

	return ctx.SendStatus(http.StatusOK)
}

// onCardSetUp is a card the client finished setting up after the bank's authentication: its charge can be queued.
func (c *PaymentController) onCardSetUp(ctx context.Context, event stripe.Event) error {
	subscriptionID, err := subscriptionIDOf(event)
	if err != nil {
		return err
	}

	metadata, _ := event.Data.Object["metadata"].(map[string]any)
	userID, _ := metadata["user_id"].(string)
	err = uuid.Validate(userID)
	if err != nil {
		return fmt.Errorf("%w: user_id: %w", errs.ErrMalformedWebhookPayload, err)
	}

	paymentMethodID := event.GetObjectValue("payment_method")
	if paymentMethodID == "" {
		return fmt.Errorf("%w: payment_method: missing", errs.ErrMalformedWebhookPayload)
	}

	return c.usecase.OnCardSetUp(ctx, payment_usecases.OnCardSetUpInput{
		SubscriptionID:  subscriptionID,
		UserID:          userID,
		PaymentMethodID: paymentMethodID,
		Now:             time.Now().UTC(),
	})
}

func (c *PaymentController) onPaymentSucceeded(ctx context.Context, event stripe.Event) error {
	subscriptionID, err := subscriptionIDOf(event)
	if err != nil {
		return err
	}

	amountCents, err := strconv.ParseInt(event.GetObjectValue("amount"), 10, 64)
	if err != nil {
		return fmt.Errorf("%w: %w", errs.ErrMalformedWebhookPayload, err)
	}

	// The payment happened when Stripe created the event, not when it reached us: a retried event can arrive days
	// later. The wide event already records when it arrived.
	if event.Created <= 0 {
		return fmt.Errorf("%w: created: missing", errs.ErrMalformedWebhookPayload)
	}

	return c.usecase.OnPaymentReceived(ctx, subscription_usecases.OnPaymentReceivedInput{
		SubscriptionID:  subscriptionID,
		PaymentIntentID: event.GetObjectValue("id"),
		AmountCents:     amountCents,
		Provider:        stripeProvider,
		PaidAt:          time.Unix(event.Created, 0).UTC(),
	})
}

// subscriptionIDOf reads the subscription the API wrote in the metadata of the charge, or of the card setup, it
// created at Stripe.
func subscriptionIDOf(event stripe.Event) (string, error) {
	metadata, _ := event.Data.Object["metadata"].(map[string]any)
	subscriptionID, _ := metadata["subscription_id"].(string)

	err := uuid.Validate(subscriptionID)
	if err != nil {
		return "", fmt.Errorf("%w: subscription_id: %w", errs.ErrMalformedWebhookPayload, err)
	}

	return subscriptionID, nil
}
