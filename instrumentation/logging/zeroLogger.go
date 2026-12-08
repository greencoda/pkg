package logging

import (
	"os"

	"github.com/rs/zerolog"

	"github.com/greencoda/pkg/instrumentation/logging/logFormat"
	"github.com/greencoda/pkg/instrumentation/logging/logLevel"
)

type ZeroLoggerParams struct {
	LogLevel  logLevel.LogLevel
	LogFormat logFormat.LogFormat
}

// NewZeroLogger returns a new zerolog.Logger set up based on the release stage
func NewZeroLogger(params ZeroLoggerParams) zerolog.Logger {
	logger := zerolog.New(os.Stdout).With().Timestamp().Logger()

	// Set log level based on params
	switch params.LogLevel {
	case logLevel.DEBUG:
		logger = logger.Level(zerolog.DebugLevel)
	case logLevel.INFO:
		logger = logger.Level(zerolog.InfoLevel)
	case logLevel.WARN:
		logger = logger.Level(zerolog.WarnLevel)
	case logLevel.ERROR:
		logger = logger.Level(zerolog.ErrorLevel)
	case logLevel.FATAL:
		logger = logger.Level(zerolog.FatalLevel)
	case logLevel.PANIC:
		logger = logger.Level(zerolog.PanicLevel)
	}

	// Adjust log format based on params
	switch params.LogFormat {
	case logFormat.JSON:
		// Return the logger as is for JSON format
		return logger
	case logFormat.TEXT:
		// Set the logger to use console writer for text format
		return logger.Output(zerolog.ConsoleWriter{
			TimeFormat: zerolog.TimeFieldFormat,
			Out:        os.Stderr,
		})
	}

	return logger
}
