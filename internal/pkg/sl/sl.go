// Package sl holds the slog setup and helpers.
package sl

import (
	"log/slog"
	"os"
)

func Error(err error) slog.Attr {
	return slog.String("error", err.Error())
}

func SetupLogger(env string) *slog.Logger {
	if env == "prod" {
		return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}

	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
}
