package config_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Rabi-IT/rabi-food-core/config"
)

func setValidConfig(t *testing.T) {
	t.Helper()

	port, secret, gotrueURL, gotrueKey := config.ApiPort, config.AuthSecret, config.GoTrueURL, config.GoTrueServiceKey
	stripeKey, webhookSecret, env, db := config.StripeSecretKey, config.StripeWebhookSecret, config.Env, *config.Database
	t.Cleanup(func() {
		config.ApiPort, config.AuthSecret, config.GoTrueURL, config.GoTrueServiceKey = port, secret, gotrueURL, gotrueKey
		config.StripeSecretKey, config.StripeWebhookSecret, config.Env, *config.Database = stripeKey, webhookSecret, env, db
	})

	config.ApiPort = "3000"
	config.AuthSecret = "a-secret-with-at-least-thirty-two-chars"
	config.GoTrueURL = "http://gotrue"
	config.GoTrueServiceKey = "service-key"
	config.StripeSecretKey = "sk_test"
	config.StripeWebhookSecret = "whsec_test"
	config.Env = "production"
	*config.Database = config.DatabaseConfig{Host: "db", Port: "5432", DatabaseName: "app", User: "app", Password: "pw"}
}

func Test_Validate(t *testing.T) {
	t.Run("should accept a complete configuration", func(t *testing.T) {
		setValidConfig(t)

		require.NoError(t, config.Validate())
	})

	t.Run("should name every missing setting", func(t *testing.T) {
		setValidConfig(t)
		config.StripeWebhookSecret = ""
		config.Database.Password = ""

		err := config.Validate()

		require.ErrorIs(t, err, config.ErrMissingSetting)
		require.ErrorContains(t, err, "STRIPE_WEBHOOK_SECRET")
		require.ErrorContains(t, err, "DATABASE_PASSWORD")
	})

	t.Run("should reject a short auth secret", func(t *testing.T) {
		setValidConfig(t)
		config.AuthSecret = "short"

		require.ErrorIs(t, config.Validate(), config.ErrShortAuthSecret)
	})

	t.Run("should reject an unknown environment", func(t *testing.T) {
		setValidConfig(t)
		config.Env = ""

		require.ErrorIs(t, config.Validate(), config.ErrUnknownEnv)
	})
}
