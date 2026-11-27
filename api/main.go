package main

import (
	"context"

	"github.com/Rabi-IT/rabi-food-core/config"
	apiCron "github.com/Rabi-IT/rabi-food-core/libs/cron"
	"github.com/Rabi-IT/rabi-food-core/libs/database"
	"github.com/Rabi-IT/rabi-food-core/libs/di"
	"github.com/Rabi-IT/rabi-food-core/libs/http"
	"github.com/Rabi-IT/rabi-food-core/libs/logger"

	"github.com/samber/do"
)

func main() {
	l := logger.New().Logger()
	ctx := logger.WithContext(context.Background(), &l)

	err := config.Validate()
	if err != nil {
		l.Fatal().Err(err).Msg("Invalid configuration")
	}

	l.
		Info().
		Str("env", config.Env.String()).
		Msg("Starting Rabi Food Core Server...")

	injector := di.Injector()

	db := do.MustInvoke[database.Database](injector)

	err = db.Start(ctx)
	if err != nil {
		l.Fatal().Err(err).Msg("Failed to start database")
	}

	// Cron scheduler
	apiCron.Start(ctx, injector)

	httpServer := do.MustInvoke[http.HTTPServer](injector)

	err = httpServer.Start()
	if err != nil {
		l.Fatal().Err(err).Msg("Failed to start HTTP server")
	}
}
