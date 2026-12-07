package payment_usecases_test

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

// The cases below only skip, so the suite starts no environment: when the first one is
// implemented, copy SetupSuite, SetupSubTest and TearDownSuite from another feature's suite.
type TestSuite struct {
	suite.Suite
}

func TestMySuite(t *testing.T) {
	suite.Run(t, new(TestSuite))
}

const needsStripe = "Not covered yet: needs Stripe faked in the test environment"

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

	t.Run("should return PAYMENT_ALREADY_PROCESSED for a subscription already paid", func() {
		t.T().Skip(needsStripe)
	})

	t.Run("should return 404 for another customer's subscription", func() {
		t.T().Skip("Not covered yet, and expected to fail: Charge reads the subscription by ID alone, " +
			"without the session user or the X-Tenant-ID tenant")
	})
}
