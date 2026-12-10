package controller

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/Rabi-IT/rabi-food-core/config"
	"github.com/Rabi-IT/rabi-food-core/features/subscription/usecases"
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
func (c *SubscriptionController) OnStripeEvent(ctx *fiber.Ctx) error {
	uctx := ctx.UserContext()
	logger.GetWideEvent(uctx).Event = "subscription-payment-received"

	event, err := webhook.ConstructEvent(ctx.Body(), ctx.Get("Stripe-Signature"), config.StripeWebhookSecret)
	if err != nil {
		return fmt.Errorf("%w: %w", errs.ErrInvalidWebhookSignature, err)
	}

	// Stripe requires 200 for unhandled event types, otherwise it retries indefinitely.
	if event.Type != stripe.EventTypePaymentIntentSucceeded {
		return ctx.SendStatus(http.StatusOK)
	}

	err = c.onPaymentSucceeded(uctx, event)
	if err != nil {
		return err
	}

	return ctx.SendStatus(http.StatusOK)
}

func (c *SubscriptionController) onPaymentSucceeded(ctx context.Context, event stripe.Event) error {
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

	return c.usecase.OnPaymentReceived(ctx, usecases.OnPaymentReceivedInput{
		SubscriptionID:  subscriptionID,
		PaymentIntentID: event.GetObjectValue("id"),
		AmountCents:     amountCents,
		Provider:        stripeProvider,
		PaidAt:          time.Unix(event.Created, 0).UTC(),
	})
}

// subscriptionIDOf reads the subscription the API wrote in the metadata of the charge it created at Stripe.
func subscriptionIDOf(event stripe.Event) (string, error) {
	metadata, _ := event.Data.Object["metadata"].(map[string]any)
	subscriptionID, _ := metadata["subscription_id"].(string)

	err := uuid.Validate(subscriptionID)
	if err != nil {
		return "", fmt.Errorf("%w: subscription_id: %w", errs.ErrMalformedWebhookPayload, err)
	}

	return subscriptionID, nil
}
