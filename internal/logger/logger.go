package logger

type Logger interface {
	Info(msg string, fields ...any)
	Error(msg string, fields ...any)
	Debug(msg string, fields ...any)
}

type LogConfig struct {
	Level string `required:"true" split_words:"true"`
}

// GetLogger returns a new logger.
func GetLogger(cfg LogConfig) Logger {
	logger := newSlogLogger(cfg)
	return logger
}
