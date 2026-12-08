package logging

import (
	"github.com/rs/zerolog"
	"go.uber.org/fx/fxevent"

	fxzerolog "github.com/efectn/fx-zerolog"

	"github.com/greencoda/pkg/constant/releaseStage"
)

type FXLoggerParams struct {
	ReleaseStage releaseStage.ReleaseStage
	Logger       zerolog.Logger
}

// NewFXLogger returns a new fxevent.Logger for the FX lifecycle events
func NewFXLogger(
	params FXLoggerParams,
) fxevent.Logger {
	if params.ReleaseStage == releaseStage.PRODUCTION {
		return fxevent.NopLogger
	}

	return &fxzerolog.ZeroLogger{
		Logger: params.Logger,
	}
}
