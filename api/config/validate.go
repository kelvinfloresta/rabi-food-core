package config

import (
	"errors"
	"fmt"
)

var (
	ErrMissingSetting  = errors.New("required setting is missing")
	ErrShortAuthSecret = errors.New("AUTH_SECRET is too short")
	ErrUnknownEnv      = errors.New("ENV must be development, production or test")
)

// minAuthSecretLength is the shortest secret accepted for signing HS256 tokens.
const minAuthSecretLength = 32

// Validate reports every critical setting that is missing or invalid, so the API refuses to start instead
// of failing on the first request that needs it, or worse, running unprotected (an empty webhook secret
// accepts forged payments).
func Validate() error {
	required := []struct {
		name  string
		value string
	}{
		{"API_PORT", ApiPort},
		{"AUTH_SECRET", AuthSecret},
		{"GOTRUE_URL", GoTrueURL},
		{"GOTRUE_SERVICE_KEY", GoTrueServiceKey},
		{"STRIPE_SECRET_KEY", StripeSecretKey},
		{"STRIPE_WEBHOOK_SECRET", StripeWebhookSecret},
		{"DATABASE_HOST", Database.Host},
		{"DATABASE_PORT", Database.Port},
		{"DATABASE_NAME", Database.DatabaseName},
		{"DATABASE_USER", Database.User},
		{"DATABASE_PASSWORD", Database.Password},
	}

	var errs []error
	for _, setting := range required {
		if setting.value == "" {
			errs = append(errs, fmt.Errorf("%w: %s", ErrMissingSetting, setting.name))
		}
	}

	if AuthSecret != "" && len(AuthSecret) < minAuthSecretLength {
		errs = append(errs, fmt.Errorf("%w: at least %d characters", ErrShortAuthSecret, minAuthSecretLength))
	}

	if !Env.IsDevelopment() && !Env.IsProduction() && !Env.IsTest() {
		errs = append(errs, fmt.Errorf("%w, got %q", ErrUnknownEnv, Env))
	}

	return errors.Join(errs...)
}
