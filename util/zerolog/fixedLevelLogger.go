package zerolog

import (
	"strings"

	"github.com/rs/zerolog"
)

type fixedLevelLogger struct {
	level  zerolog.Level
	logger zerolog.Logger
}

func NewFixedLevelLogger(level zerolog.Level, logger zerolog.Logger) fixedLevelLogger {
	return fixedLevelLogger{
		level:  level,
		logger: logger,
	}
}

func (w fixedLevelLogger) Write(p []byte) (int, error) {
	w.logger.Debug().Msg(strings.TrimSpace(string(p)))

	return len(p), nil
}
