package config

import "os"

var (
	ApiPort    = os.Getenv("API_PORT")
	ApiVersion = os.Getenv("API_VERSION")
	AuthSecret = os.Getenv("AUTH_SECRET")
	Env        = environment(os.Getenv("ENV"))
	// LogLevel is a zerolog level name: trace, debug, info, warn, error, fatal, panic or disabled.
	LogLevel = getEnv("LOG_LEVEL", "info")
	// LogFormat is "json" or "text". Empty means JSON in production and text elsewhere.
	LogFormat            = os.Getenv("LOG_FORMAT")
	GoTrueURL            = os.Getenv("GOTRUE_URL")
	GoTrueServiceKey     = os.Getenv("GOTRUE_SERVICE_KEY")
	StripeSecretKey      = os.Getenv("STRIPE_SECRET_KEY")
	StripePublishableKey = os.Getenv("STRIPE_PUBLISHABLE_KEY")
	StripeWebhookSecret  = os.Getenv("STRIPE_WEBHOOK_SECRET")
	// GrafanaReaderPassword is the password of the platform dashboards' database login, set by the migrate
	// command. Empty skips that setup (local development has no dashboards).
	GrafanaReaderPassword = os.Getenv("GRAFANA_READER_PASSWORD")
	Database              = &DatabaseConfig{
		Host:         os.Getenv("DATABASE_HOST"),
		DatabaseName: os.Getenv("DATABASE_NAME"),
		User:         os.Getenv("DATABASE_USER"),
		Password:     os.Getenv("DATABASE_PASSWORD"),
		Port:         os.Getenv("DATABASE_PORT"),
	}
)

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

type DatabaseConfig struct {
	Host string
	User string
	// Password contains database password - gosec ignore
	Password     string // #nosec G117
	DatabaseName string
	Port         string
}

func (d DatabaseConfig) String() string {
	return "host=" + d.Host + " user=" + d.User + " port=" + d.Port + " database=" + d.DatabaseName + " password=**"
}
