package logging

import (
	"log/slog"
	"os"
	"time"

	"github.com/lmittmann/tint"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

func SetupLogger(env string) *slog.Logger {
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
	prettyHandler := NewPrettyHandler(tintHandler, os.Stdout)
	return slog.New(prettyHandler)
}
