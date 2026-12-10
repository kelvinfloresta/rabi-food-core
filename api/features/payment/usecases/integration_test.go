package payment_usecases_test

import (
	"net/http"
	"testing"

	payment_usecases "github.com/Rabi-IT/rabi-food-core/features/payment/usecases"
	"github.com/Rabi-IT/rabi-food-core/fixtures"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"
	"github.com/Rabi-IT/rabi-food-core/libs/http/middlewares"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"
)

type TestSuite struct {
	suite.Suite

	api *fixtures.Api
}

func (t *TestSuite) SetupSuite() {
	t.api = fixtures.NewApi()
	t.api.Start(t.T())
}

func (t *TestSuite) SetupSubTest() {
	fixtures.CleanDatabase(t.T())
}

func (t *TestSuite) TearDownSuite() {
	t.api.Stop(t.T())
}

func TestMySuite(t *testing.T) {
	suite.Run(t, new(TestSuite))
}

const needsStripe = "Pending: needs Stripe's test environment"

const chargeURI = "/payment/charge"

func chargeBody(subscriptionID string) map[string]string {
	return map[string]string{"subscriptionId": subscriptionID}
}

func (t *TestSuite) Test_PaymentIntegration_GetProfile() {
	t.Run("should return the session customer's saved card", func() {
		t.T().Skip(needsStripe)
	})

	t.Run("should answer that a customer who never set up a card has none", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)

		profile := payment_usecases.GetProfileOutput{}
		fixtures.HTTP.NewClient(t.T(), fixtures.Auth.UserAuth(t.T(), tenant.ID, "")).GET("/payment/profile").
			Expect().
			Status(http.StatusOK).
			JSON().Decode(&profile)

		t.False(profile.HasPaymentMethod)
		t.Nil(profile.Card)
	})

	// The card is the customer's, not the tenant's: the one saved in a purchase serves them in every tenant.
	t.Run("should return the same card in any tenant", func() {
		t.T().Skip(needsStripe)
	})
}

// The queue charges at Stripe; which result leads to what is unit tested in charge_queued_test.go.
func (t *TestSuite) Test_PaymentIntegration_ChargeQueued() {
	t.Run("should charge the due charges of the queue with the saved cards, and leave the queue when paid", func() {
		t.T().Skip(needsStripe)
	})

	t.Run("should keep the charge of a subscription in the queue for later after a temporary failure", func() {
		t.T().Skip(needsStripe)
	})

	t.Run("should take the charge out of the queue with its error when the bank refuses the card", func() {
		t.T().Skip(needsStripe)
	})

	t.Run("should take the charge out of the queue when the bank asks for authentication", func() {
		t.T().Skip("Pending: TODO, telling the customer to come back and authenticate")
	})

	t.Run("should never take a charge another worker holds", func() {
		t.T().Skip(needsStripe)
	})
}

func (t *TestSuite) Test_PaymentIntegration_Charge() {
	t.Run("should set up a new card and queue the charge, answering 202", func() {
		t.T().Skip(needsStripe)
	})

	t.Run("should queue the charge with the saved card, answering 202", func() {
		t.T().Skip(needsStripe)
	})

	t.Run("should return 402 NO_PAYMENT_METHOD without a card or a saved one, queuing nothing", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{Unpaid: true})

		fixtures.HTTP.NewClient(t.T(), p.Customer).POST(chargeURI).
			WithJSON(chargeBody(p.ID)).
			Expect().
			Status(http.StatusPaymentRequired).
			JSON().Object().HasValue("code", errs.ErrNoPaymentMethod.Code)

		t.Nil(fixtures.Subscription.ChargeQueue(t.T(), p.ID).NextChargeAt)
	})

	t.Run("should answer the setup's client secret when the bank asks for authentication, queuing nothing yet", func() {
		t.T().Skip(needsStripe)
	})

	t.Run("should return 402 PAYMENT_DECLINED when the bank refuses the card at the setup", func() {
		t.T().Skip(needsStripe)
	})

	// A double click, or a retry after the webhook: the same answer as the first charge.
	t.Run("should answer success without charging again for a subscription already paid", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), nil)

		response := fixtures.HTTP.NewClient(t.T(), p.Customer).POST(chargeURI).
			WithJSON(chargeBody(p.ID)).
			Expect().
			Status(http.StatusAccepted)

		fields := fixtures.Logger.Request(t.T(), response.Header("X-Request-ID").Raw())
		t.Equal(p.ID, fields["subscription_id"])
		t.Equal(true, fields["payment.idempotency_hit"])
	})

	// The subscription ID comes from the body, so the lookup alone must keep a customer to their own
	// subscriptions: otherwise anyone could pay, or block with Stripe's idempotency key, someone else's.
	t.Run("should return 404 SUBSCRIPTION_NOT_FOUND for another customer's subscription", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{Unpaid: true})

		customerClient := fixtures.HTTP.NewClient(t.T(), fixtures.Auth.UserAuth(t.T(), p.Customer.TenantID, ""))
		response := customerClient.POST(chargeURI).
			WithJSON(chargeBody(p.ID)).
			Expect().
			Status(http.StatusNotFound)
		response.JSON().Object().HasValue("code", errs.ErrSubscriptionNotFound.Code)

		// The response hides why it was not found, so the log line names the subscription: with the session
		// user and tenant it already carries, that is enough to find out why.
		fields := fixtures.Logger.Request(t.T(), response.Header("X-Request-ID").Raw())
		t.Equal(p.ID, fields["subscription_id"])
	})

	// The charge is recorded for the X-Tenant-ID tenant, so it must be the subscription's own.
	t.Run("should return 404 SUBSCRIPTION_NOT_FOUND for the customer's subscription in another tenant", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{Unpaid: true})
		p.Customer.TenantID = fixtures.Tenant.Create(t.T(), nil).ID

		fixtures.HTTP.NewClient(t.T(), p.Customer).POST(chargeURI).
			WithJSON(chargeBody(p.ID)).
			Expect().
			Status(http.StatusNotFound).
			JSON().Object().HasValue("code", errs.ErrSubscriptionNotFound.Code)
	})

	t.Run("should return 404 SUBSCRIPTION_NOT_FOUND for a subscription that does not exist", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{Unpaid: true})

		fixtures.HTTP.NewClient(t.T(), p.Customer).POST(chargeURI).
			WithJSON(chargeBody(uuid.Must(uuid.NewV7()).String())).
			Expect().
			Status(http.StatusNotFound).
			JSON().Object().HasValue("code", errs.ErrSubscriptionNotFound.Code)
	})

	// Stripe creates a new charge only after the idempotency key expires, 24 hours later.
	t.Run("should keep the first charge and return 409 PAYMENT_EXTERNAL_ID_CONFLICT for a new one", func() {
		t.T().Skip(needsStripe)
	})

	// With 3DS the setup ends in the browser, so the card is only known when its webhook arrives.
	t.Run("should queue the charge when the webhook of a card setup arrives", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), &fixtures.PurchaseInput{Unpaid: true})
		userID := fixtures.Subscription.GetPurchase(t.T(), p).UserID

		status := fixtures.Subscription.CardSetUp(t.T(), p.ID, userID, "pm_1")

		t.Equal(http.StatusOK, status)
		queue := fixtures.Subscription.ChargeQueue(t.T(), p.ID)
		t.NotNil(queue.NextChargeAt)
		t.Zero(queue.ChargeAttempts)
	})

	// Sending the event again would not make it payable: Stripe must not retry it.
	t.Run("should answer 200 to the webhook of a card setup for a subscription already paid, queuing nothing", func() {
		p := fixtures.Subscription.NewPurchase(t.T(), nil)
		userID := fixtures.Subscription.GetPurchase(t.T(), p).UserID

		status := fixtures.Subscription.CardSetUp(t.T(), p.ID, userID, "pm_1")

		t.Equal(http.StatusOK, status)
		t.Nil(fixtures.Subscription.ChargeQueue(t.T(), p.ID).NextChargeAt)
	})

	t.Run("should charge again with another card after a decline", func() {
		t.T().Skip("Pending: delivery 2, declined payment")
	})

	t.Run("should refuse to charge a purchase that expired", func() {
		t.T().Skip("Pending: delivery 3, expiration of unpaid purchases")
	})

	t.Run("should return 400 VALIDATION_ERROR without the subscription", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)

		response := middlewares.ValidationErrorResponse{}
		fixtures.HTTP.NewClient(t.T(), fixtures.Auth.UserAuth(t.T(), tenant.ID, "")).POST(chargeURI).
			WithJSON(map[string]string{}).
			Expect().
			Status(http.StatusBadRequest).
			JSON().Decode(&response)

		t.Require().Len(response.Errors, 1)
		t.Equal("subscriptionId", response.Errors[0].Field)
		t.Equal("required", response.Errors[0].Tag)
	})

	t.Run("should return 400 INVALID_BODY for a malformed body", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)

		customerClient := fixtures.HTTP.NewClient(t.T(), fixtures.Auth.UserAuth(t.T(), tenant.ID, ""))
		customerClient.POST(chargeURI).
			WithHeader("Content-Type", "application/json").
			WithText("{not json").
			Expect().
			Status(http.StatusBadRequest).
			JSON().Object().HasValue("code", errs.ErrInvalidBody.Code)
	})
}
