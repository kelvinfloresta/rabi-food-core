package payment_usecases

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	g "github.com/Rabi-IT/rabi-food-core/features/payment/gateway"
	subscription_gateway "github.com/Rabi-IT/rabi-food-core/features/subscription/gateway"
	subscription_usecases "github.com/Rabi-IT/rabi-food-core/features/subscription/usecases"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"
	"github.com/Rabi-IT/rabi-food-core/libs/logger"
)

const (
	paymentCurrency = "brl"
	// chargeBatchSize is how many charges one run takes: one statement claims them and one records how they went.
	chargeBatchSize = 20
	// chargeConcurrency is how many provider calls of a batch run at once: enough to finish a batch quickly, few
	// enough to stay far below the provider's rate limit.
	chargeConcurrency = 5
	// chargeLease is longer than a batch of provider calls can take: a claim older than that belongs to a worker
	// that died, and the next run takes it again.
	chargeLease = 10 * time.Minute
	// After chargeMaxAttempts failures the charge leaves the queue with its last error.
	chargeMaxAttempts = 8
	chargeFirstRetry  = time.Minute
	chargeMaxRetry    = time.Hour
)

// ChargeQueued charges one batch of the due charges of the queue with the customers' saved cards. The webhook of
// each successful charge activates its subscription, as for any payment.
func (c *PaymentCase) ChargeQueued(ctx context.Context, now time.Time) error {
	claimed, err := c.subscriptionCase.ClaimCharges(ctx, subscription_gateway.ClaimChargesFilter{
		Now:   now,
		Lease: chargeLease,
		Limit: chargeBatchSize,
	})
	if err != nil {
		return err
	}

	if len(claimed) == 0 {
		return nil
	}

	profiles, err := c.profilesOf(ctx, claimed)
	if err != nil {
		// The claims expire with their lease, and the next run takes them again.
		return err
	}

	// The provider calls run in parallel; each writes only its own result, so the batch is recorded in one
	// statement once all have answered.
	results := make([]subscription_gateway.RecordChargeResultsInput, len(claimed))
	slots := make(chan struct{}, chargeConcurrency)
	var wg sync.WaitGroup
	for index, charge := range claimed {
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()

			err := c.chargeClaimed(ctx, charge, profiles[charge.UserID])
			if err != nil {
				// One failed charge does not stop the batch: its result records it.
				logger.GetWideEvent(ctx).TrackPaymentNonFatalError(err)
			}

			results[index] = chargeResult(charge, err, now)
		})
	}
	wg.Wait()

	return c.subscriptionCase.RecordChargeResults(ctx, results)
}

// profilesOf reads the payment profiles of a whole batch in one query, by user.
func (c *PaymentCase) profilesOf(
	ctx context.Context, claimed []subscription_gateway.ClaimChargesOutput,
) (map[string]g.ListOutput, error) {
	userIDs := make([]string, 0, len(claimed))
	for _, charge := range claimed {
		userIDs = append(userIDs, charge.UserID)
	}

	profiles, err := c.profiles.List(ctx, g.ListFilter{UserIDs: userIDs})
	if err != nil {
		return nil, err
	}

	byUser := make(map[string]g.ListOutput, len(profiles))
	for _, profile := range profiles {
		byUser[profile.UserID] = profile
	}

	return byUser, nil
}

func (c *PaymentCase) chargeClaimed(
	ctx context.Context, charge subscription_gateway.ClaimChargesOutput, profile g.ListOutput,
) error {
	if profile.ProviderCustomerID == nil || profile.ProviderPaymentMethodID == nil {
		return errs.ErrNoPaymentMethod
	}

	intentID, err := c.ensureCharge(ctx, charge, *profile.ProviderCustomerID)
	if err != nil {
		return err
	}

	_, err = c.payment.ConfirmOffSession(ctx, g.ConfirmOffSessionInput{
		PaymentIntentID: intentID,
		PaymentMethodID: *profile.ProviderPaymentMethodID,
	})

	return err
}

// ensureCharge opens the subscription's charge at the provider on the first attempt.
func (c *PaymentCase) ensureCharge(
	ctx context.Context, charge subscription_gateway.ClaimChargesOutput, customerID string,
) (string, error) {
	if charge.ExternalPaymentID != nil {
		return *charge.ExternalPaymentID, nil
	}

	intentID, err := c.payment.Create(ctx, g.CreateInput{
		CustomerID:     customerID,
		SubscriptionID: charge.ID,
		TenantID:       charge.TenantID,
		AmountCents:    charge.Amount,
		Currency:       paymentCurrency,
	})
	if err != nil {
		return "", err
	}

	err = c.subscriptionCase.AttachExternalPayment(ctx, subscription_usecases.AttachExternalPaymentInput{
		SubscriptionID:    charge.ID,
		ExternalPaymentID: intentID,
	})
	if err != nil {
		return "", fmt.Errorf("record charge: %w", err)
	}

	return intentID, nil
}

// chargeResult decides what the queue does next with a charge: leave it (charged, or a failure only the customer
// can fix), or try again later, waiting twice as long after each failure.
func chargeResult(
	charge subscription_gateway.ClaimChargesOutput, err error, now time.Time,
) subscription_gateway.RecordChargeResultsInput {
	result := subscription_gateway.RecordChargeResultsInput{SubscriptionID: charge.ID}
	if err == nil {
		return result
	}

	result.Error = errs.CodeOf(err)
	if isFinalChargeError(err) || charge.ChargeAttempts >= chargeMaxAttempts {
		return result
	}

	wait := min(chargeFirstRetry<<(charge.ChargeAttempts-1), chargeMaxRetry)
	next := now.Add(wait)
	result.NextChargeAt = &next

	return result
}

// isFinalChargeError is a failure that trying again cannot fix: the customer has to act.
func isFinalChargeError(err error) bool {
	return errors.Is(err, errs.ErrPaymentDeclined) ||
		errors.Is(err, errs.ErrPaymentAuthenticationRequired) ||
		errors.Is(err, errs.ErrNoPaymentMethod)
}
