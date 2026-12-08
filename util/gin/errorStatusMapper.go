package gin

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

var DefaultErrorStatusCode = http.StatusInternalServerError

type ErrorStatusMapping struct {
	TargetError error
	StatusCode  int
}

type ErrorStatusMapper struct {
	errorHandler *ErrorHandler

	errorStatusMapping map[error]int
	defaultStatusCode  int
}

func (h *ErrorHandler) NewErrorStatusMapper() *ErrorStatusMapper {
	return &ErrorStatusMapper{
		errorHandler: h,

		defaultStatusCode:  DefaultErrorStatusCode,
		errorStatusMapping: make(map[error]int),
	}
}

func (esm *ErrorStatusMapper) WithMappings(mapping ...ErrorStatusMapping) *ErrorStatusMapper {
	for _, m := range mapping {
		esm.errorStatusMapping[m.TargetError] = m.StatusCode
	}

	return esm
}

func (esm *ErrorStatusMapper) WithDefaultStatusCode(statusCode int) *ErrorStatusMapper {
	esm.defaultStatusCode = statusCode

	return esm
}

func (esm *ErrorStatusMapper) HandleError(ctx *gin.Context, err error) {
	for targetErr, mappedStatusCode := range esm.errorStatusMapping {
		if errors.Is(err, targetErr) {
			esm.errorHandler.HandleError(ctx, mappedStatusCode, err)
			return
		}
	}

	esm.errorHandler.HandleError(ctx, esm.defaultStatusCode, err)
}
