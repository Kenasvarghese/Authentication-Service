package logger

import (
	"log/slog"
	"os"
)

type logger struct {
	logger *slog.Logger
}

func newSlogLogger(cfg LogConfig) Logger {
	var level slog.Level
	switch cfg.Level {
	case "info":
		level = slog.LevelInfo
	case "error":
		level = slog.LevelError
	case "debug":
		level = slog.LevelDebug
	default:
		level = slog.LevelInfo
	}
	l := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
	}))
	return &logger{logger: l}
}

func (l *logger) Info(msg string, fields ...any) {
	l.logger.Info(msg, fields...)
}

func (l *logger) Error(msg string, fields ...any) {
	l.logger.Error(msg, fields...)
}

func (l *logger) Debug(msg string, fields ...any) {
	l.logger.Debug(msg, fields...)
}
