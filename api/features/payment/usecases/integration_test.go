package payment_usecases_test

import (
	"net/http"
	"testing"

	"github.com/Rabi-IT/rabi-food-core/fixtures"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"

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

const needsStripe = "Not covered yet: needs Stripe faked in the test environment"

const chargeURI = "/payment/charge"

func chargeBody(subscriptionID string) map[string]string {
	return map[string]string{"subscriptionId": subscriptionID}
}

func (t *TestSuite) Test_PaymentIntegration_GetProfile() {
	t.Run("should return the session customer's saved payment profile", func() {
		t.T().Skip(needsStripe)
	})
}

func (t *TestSuite) Test_PaymentIntegration_Charge() {
	t.Run("should charge a pending subscription with a new card", func() {
		t.T().Skip(needsStripe)
	})

	t.Run("should charge a pending subscription with the saved card", func() {
		t.T().Skip(needsStripe)
	})

	t.Run("should report when the card requires an extra action", func() {
		t.T().Skip(needsStripe)
	})

	t.Run("should return 409 PAYMENT_ALREADY_PROCESSED for a subscription already paid", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		fixtures.Subscription.UpsertConfig(t.T(), nil, fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID))
		customer := fixtures.Auth.UserAuth(t.T(), tenant.ID, "")
		subscriptionID := fixtures.Subscription.Create(t.T(), nil, customer)
		subscription, _ := fixtures.Subscription.GetByID(t.T(), subscriptionID, customer)
		paid := fixtures.Subscription.PaymentReceived(t.T(), subscriptionID, subscription.PaymentAmount)
		t.Require().Equal(http.StatusOK, paid)

		customerClient := fixtures.HTTP.NewClient(t.T(), customer)
		customerClient.POST(chargeURI).
			WithJSON(chargeBody(subscriptionID)).
			Expect().
			Status(http.StatusConflict).
			JSON().Object().HasValue("code", errs.ErrPaymentAlreadyProcessed.Code)
	})

	// The subscription ID comes from the body, so the lookup alone must keep a customer to their own
	// subscriptions: otherwise anyone could pay, or block with Stripe's idempotency key, someone else's.
	t.Run("should return 404 SUBSCRIPTION_NOT_FOUND for another customer's subscription", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		fixtures.Subscription.UpsertConfig(t.T(), nil, fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID))
		anotherCustomer := fixtures.Auth.UserAuth(t.T(), tenant.ID, "")
		subscriptionID := fixtures.Subscription.Create(t.T(), nil, anotherCustomer)

		customerClient := fixtures.HTTP.NewClient(t.T(), fixtures.Auth.UserAuth(t.T(), tenant.ID, ""))
		response := customerClient.POST(chargeURI).
			WithJSON(chargeBody(subscriptionID)).
			Expect().
			Status(http.StatusNotFound)
		response.JSON().Object().HasValue("code", errs.ErrSubscriptionNotFound.Code)

		// The response hides why it was not found, so the log line names the subscription: with the
		// session user and tenant it already carries, that is enough to find out why.
		fields := fixtures.Logger.Request(t.T(), response.Header("X-Request-ID").Raw())
		t.Equal(subscriptionID, fields["subscription_id"])
	})

	// The payment is recorded for the X-Tenant-ID tenant, so it must be the subscription's own.
	t.Run("should return 404 SUBSCRIPTION_NOT_FOUND for the customer's subscription in another tenant", func() {
		tenant := fixtures.Tenant.Create(t.T(), nil)
		fixtures.Subscription.UpsertConfig(t.T(), nil, fixtures.Auth.TenantOwnerAuth(t.T(), tenant.ID, tenant.UserID))
		customer := fixtures.Auth.UserAuth(t.T(), tenant.ID, "")
		subscriptionID := fixtures.Subscription.Create(t.T(), nil, customer)
		otherTenant := fixtures.Tenant.Create(t.T(), nil)

		customerInOtherTenant := customer
		customerInOtherTenant.TenantID = otherTenant.ID

		customerClient := fixtures.HTTP.NewClient(t.T(), customerInOtherTenant)
		customerClient.POST(chargeURI).
			WithJSON(chargeBody(subscriptionID)).
			Expect().
			Status(http.StatusNotFound).
			JSON().Object().HasValue("code", errs.ErrSubscriptionNotFound.Code)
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
