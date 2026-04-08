package logger

import (
	"os"

	"github.com/rs/zerolog"
)

// New creates a zerolog logger configured for production (JSON) or development (console).
func New(service string) zerolog.Logger {
	var base zerolog.Logger

	if os.Getenv("APP_ENV") == "development" {
		base = zerolog.New(zerolog.ConsoleWriter{Out: os.Stdout}).With().Timestamp().Logger()
	} else {
		base = zerolog.New(os.Stdout).With().Timestamp().Logger()
	}

	return base.With().Str("service", service).Logger()
}
