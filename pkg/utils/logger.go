package utils

import (
	"log/slog"
	"os"
)

// InitLogger initializes the global logger.
// For now, it just sets up a default text handler.
// We could extend this to write to a file if needed.
func InitLogger() {
	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	logger := slog.New(handler)
	slog.SetDefault(logger)
}

// LogError logs an error with a message.
func LogError(msg string, err error) {
	slog.Error(msg, "error", err)
}

// LogInfo logs an info message.
func LogInfo(msg string, args ...any) {
	slog.Info(msg, args...)
}
