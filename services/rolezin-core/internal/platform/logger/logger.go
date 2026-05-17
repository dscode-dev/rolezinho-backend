package logger

import (
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog"
)

// New constrói um logger zerolog com level e formato condizente com o env.
// Em dev: console writer humano. Em prod: JSON (mais barato pra agregadores).
func New(levelStr, env string) zerolog.Logger {
	level := parseLevel(levelStr)
	zerolog.SetGlobalLevel(level)
	zerolog.TimeFieldFormat = time.RFC3339Nano

	if env == "development" {
		return zerolog.New(zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.Kitchen}).
			With().
			Timestamp().
			Str("svc", "core").
			Logger()
	}
	return zerolog.New(os.Stdout).
		With().
		Timestamp().
		Str("svc", "core").
		Logger()
}

func parseLevel(s string) zerolog.Level {
	switch strings.ToLower(s) {
	case "trace":
		return zerolog.TraceLevel
	case "debug":
		return zerolog.DebugLevel
	case "warn", "warning":
		return zerolog.WarnLevel
	case "error":
		return zerolog.ErrorLevel
	default:
		return zerolog.InfoLevel
	}
}
