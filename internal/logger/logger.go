package logger

import (
	"log/slog"
	"os"
	"shortener/internal/config"
	"time"

	"github.com/lmittmann/tint"
)

func New(cfg *config.Config) *slog.Logger {
	var handler slog.Handler
	if cfg.Env == "dev" {
		handler = tint.NewHandler(os.Stdout, &tint.Options{
			Level:      slog.LevelDebug,
			TimeFormat: time.Kitchen,
			AddSource:  true,
		})
	} else {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
	}
	return slog.New(handler)
}
