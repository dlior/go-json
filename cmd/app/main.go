package main

import (
	"os"

	"github.com/dlior/go-json/config"
	"github.com/dlior/go-json/internal/api"
	"github.com/dlior/go-json/pkg/logger"
)

func main() {
	app := api.New(config.New(), nil)
	logger := logger.New()

	go func() {
		if err := app.Bootstrap(); err != nil {
			logger.Error("failed to bootstrap the app", "error", err)
			os.Exit(1)
		}
	}()

	app.GracefulShutdown()
}
