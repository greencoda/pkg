package gin

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	en_locale "github.com/go-playground/locales/en"
	universal_translator "github.com/go-playground/universal-translator"
	en_translation "github.com/go-playground/validator/v10/translations/en"

	"github.com/greencoda/pkg/util/gin/dto"
)

var ErrNoTranslator = errors.New("no translator found")

type ErrorHandler struct {
	validator  *validator.Validate
	translator universal_translator.Translator
}

func NewErrorHandler(validator *validator.Validate) *ErrorHandler {
	var (
		enLocale            = en_locale.New()
		universalTranslator = universal_translator.New(enLocale, enLocale)
	)

	translator, _ := universalTranslator.GetTranslator("en")
	_ = en_translation.RegisterDefaultTranslations(validator, translator)

	return &ErrorHandler{
		validator:  validator,
		translator: translator,
	}
}

func (h *ErrorHandler) GetTranslator() universal_translator.Translator {
	return h.translator
}

func (h *ErrorHandler) HandleBindError(ctx *gin.Context, err error) {
	validationErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		ctx.JSON(h.newErrorResponse(http.StatusBadRequest, fmt.Sprintf("could not bind request payload: %v", err)))
		ctx.Abort()
		return
	}

	var fieldErrors []string

	for _, fieldError := range validationErrors {
		translatedErr := fieldError.Translate(h.translator)
		if translatedErr != fieldError.Error() {
			fieldErrors = append(fieldErrors, translatedErr)
			continue
		}

		fieldErrors = append(fieldErrors, h.defaultBindErrorMessage(fieldError.Field(), fieldError.Tag()))
	}

	ctx.JSON(h.newErrorResponse(http.StatusBadRequest, strings.Join(fieldErrors, "; ")))
	ctx.Abort()
}

func (h *ErrorHandler) HandleError(ctx *gin.Context, statusCode int, err error) {
	ctx.JSON(h.newErrorResponse(statusCode, err.Error()))
	ctx.Abort()
}

func (h *ErrorHandler) HandleAnyError(ctx *gin.Context, statusCode int, err any) {
	errMessage, marshalErr := json.Marshal(err)
	if marshalErr != nil {
		ctx.JSON(h.newErrorResponse(statusCode, fmt.Sprintf("%v", err)))
		ctx.Abort()
		return
	}

	ctx.JSON(h.newErrorResponse(statusCode, string(errMessage)))
	ctx.Abort()
}

func (h *ErrorHandler) newErrorResponse(statusCode int, message string) (int, dto.ErrorResponse) {
	return statusCode, dto.ErrorResponse{
		StatusCode: statusCode,
		Error:      message,
	}
}

func (h *ErrorHandler) defaultBindErrorMessage(field, tag string) string {
	return fmt.Sprintf("field validation for '%s' failed on the '%s' tag", field, tag)
}
