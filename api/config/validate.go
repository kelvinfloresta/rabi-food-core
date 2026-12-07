package config

import (
	"errors"
	"fmt"
)

var (
	ErrMissingSetting  = errors.New("required setting is missing")
	ErrShortAuthSecret = errors.New("AUTH_SECRET is too short")
	ErrUnknownEnv      = errors.New("ENV must be development, production or test")
	ErrInvalidDuration = errors.New("setting is not a positive duration")
)

// minAuthSecretLength is the shortest secret accepted for signing HS256 tokens.
const minAuthSecretLength = 32

// Validate reports every critical setting that is missing or invalid, so the API refuses to start instead
// of failing on the first request that needs it, or worse, running unprotected (an empty webhook secret
// accepts forged payments).
func Validate() error {
	errs := missing([]setting{
		{"API_PORT", ApiPort},
		{"AUTH_SECRET", AuthSecret},
		{"GOTRUE_URL", GoTrueURL},
		{"GOTRUE_SERVICE_KEY", GoTrueServiceKey},
		{"STRIPE_SECRET_KEY", StripeSecretKey},
		{"STRIPE_WEBHOOK_SECRET", StripeWebhookSecret},
	})
	errs = append(errs, ValidateDatabase())
	errs = append(errs, invalidSettings...)

	if AuthSecret != "" && len(AuthSecret) < minAuthSecretLength {
		errs = append(errs, fmt.Errorf("%w: at least %d characters", ErrShortAuthSecret, minAuthSecretLength))
	}

	if !Env.IsDevelopment() && !Env.IsProduction() && !Env.IsTest() {
		errs = append(errs, fmt.Errorf("%w, got %q", ErrUnknownEnv, Env))
	}

	return errors.Join(errs...)
}

// ValidateDatabase reports the missing database settings: all that the migrate command needs.
func ValidateDatabase() error {
	return errors.Join(missing([]setting{
		{"DATABASE_HOST", Database.Host},
		{"DATABASE_PORT", Database.Port},
		{"DATABASE_NAME", Database.DatabaseName},
		{"DATABASE_USER", Database.User},
		{"DATABASE_PASSWORD", Database.Password},
	})...)
}

type setting struct {
	name  string
	value string
}

func missing(settings []setting) []error {
	var errs []error
	for _, s := range settings {
		if s.value == "" {
			errs = append(errs, fmt.Errorf("%w: %s", ErrMissingSetting, s.name))
		}
	}

	return errs
}
