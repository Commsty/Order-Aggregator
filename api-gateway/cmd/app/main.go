package main

import (
	"api-gateway/config"
	"api-gateway/internal/app"
	logging "api-gateway/internal/app/middleware/logging"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/joho/godotenv/autoload"
	"github.com/lmittmann/tint"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

func main() {
	cfg := config.MustLoad()

	log := setupLogger(cfg.App.Env)

	application := app.New(cfg, log)

	log.Info("Starting API gateway...")

	go application.HttpServer.MustRun()

	// Graceful shutdown
	stopChannel := make(chan os.Signal, 1)
	signal.Notify(stopChannel, syscall.SIGTERM, syscall.SIGINT)

	signal := <-stopChannel

	log.Info("Stopping API gateway...",
		slog.String("signal", signal.String()))

	application.HttpServer.Stop()

	log.Info("API gateway stopped")
}

func setupLogger(env string) *slog.Logger {
	var opts *tint.Options
	switch env {
	case envLocal, envDev:
		opts = &tint.Options{Level: slog.LevelDebug, TimeFormat: time.Kitchen}
	case envProd:
		opts = &tint.Options{Level: slog.LevelInfo, TimeFormat: time.Kitchen}
	default:
		opts = &tint.Options{Level: slog.LevelInfo, TimeFormat: time.Kitchen}
	}
	tintHandler := tint.NewHandler(os.Stdout, opts)
	prettyHandler := logging.NewPrettyHandler(tintHandler, os.Stdout)
	return slog.New(prettyHandler)
}
