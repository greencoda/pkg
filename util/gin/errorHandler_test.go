package gin_test

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	ut "github.com/go-playground/universal-translator"

	. "github.com/smartystreets/goconvey/convey"

	gin_util "github.com/greencoda/pkg/util/gin"
	byteBuffer_test_util "github.com/greencoda/pkg/util/test/byteBuffer"
)

func Test_HandleError(t *testing.T) {
	var (
		validStatus            = http.StatusInternalServerError
		validError             = errors.New("testError")
		validErrorResponseJSON = `{"statusCode":500,"error":"testError"}`
	)

	Convey("With a valid error", t, func() {
		httpTestRecorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(httpTestRecorder)

		v, ok := binding.Validator.Engine().(*validator.Validate)
		So(ok, ShouldBeTrue)

		handler := gin_util.NewErrorHandler(v)

		handler.HandleError(ctx, validStatus, validError)

		So(httpTestRecorder.Code, ShouldEqual, http.StatusInternalServerError)
		So(byteBuffer_test_util.BytesBufferToStringOrEmpty(httpTestRecorder.Body), ShouldEqual, string(validErrorResponseJSON))
	})
}

func Test_HandleAnyError(t *testing.T) {
	Convey("With a valid, marshalable error in the context", t, func() {
		var (
			validError = struct {
				Field string `json:"field"`
			}{Field: "value"}
			validErrorResponseJSON = `{"statusCode":500,"error":"{\"field\":\"value\"}"}` // Updated to match the new error structure
		)

		httpTestRecorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(httpTestRecorder)

		v, ok := binding.Validator.Engine().(*validator.Validate)
		So(ok, ShouldBeTrue)

		handler := gin_util.NewErrorHandler(v)

		handler.HandleAnyError(ctx, http.StatusInternalServerError, validError)

		So(httpTestRecorder.Code, ShouldEqual, http.StatusInternalServerError)
		So(byteBuffer_test_util.BytesBufferToStringOrEmpty(httpTestRecorder.Body), ShouldEqual, validErrorResponseJSON)
	})

	Convey("With an unmarshalable error in the context", t, func() {
		var (
			unmarshalableError = struct {
				Field complex64 `json:"field"`
			}{Field: 1 + 2i}
			unmarshalableErrorResponseJSON = `{"statusCode":500,"error":"{(1+2i)}"}` // Updated to match the new error structure
		)

		httpTestRecorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(httpTestRecorder)

		v, ok := binding.Validator.Engine().(*validator.Validate)
		So(ok, ShouldBeTrue)

		handler := gin_util.NewErrorHandler(v)

		handler.HandleAnyError(ctx, http.StatusInternalServerError, unmarshalableError)

		So(httpTestRecorder.Code, ShouldEqual, http.StatusInternalServerError)
		So(byteBuffer_test_util.BytesBufferToStringOrEmpty(httpTestRecorder.Body), ShouldEqual, unmarshalableErrorResponseJSON)
	})
}

func Test_HandleBindError(t *testing.T) {
	Convey("When binding a user email form", t, func() {
		type UserEmailForm struct {
			UserEmail *string `form:"user_email" binding:"required,email"`
		}

		var (
			validError             = errors.New("testError")
			validErrorResponse     = `{"statusCode":400,"error":"could not bind request payload: testError"}`
			validBindErrorResponse = `{"statusCode":400,"error":"UserEmail must be a valid email address"}`
			invalidUserEmail       = "invalid"
		)

		Convey("With a valid but non-validation error", func() {
			httpTestRecorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(httpTestRecorder)

			v, ok := binding.Validator.Engine().(*validator.Validate)
			So(ok, ShouldBeTrue)

			handler := gin_util.NewErrorHandler(v)

			handler.HandleBindError(ctx, validError)

			So(httpTestRecorder.Code, ShouldEqual, http.StatusBadRequest)
			So(byteBuffer_test_util.BytesBufferToStringOrEmpty(httpTestRecorder.Body), ShouldEqual, validErrorResponse)
		})

		Convey("With a validation error", func() {
			httpTestRecorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(httpTestRecorder)
			ctx.Request, _ = http.NewRequest(http.MethodGet, fmt.Sprintf("/?user_email=%s&size=%v", invalidUserEmail, 1), bytes.NewBuffer([]byte{}))
			var requestForm UserEmailForm

			validBindError := ctx.ShouldBindQuery(&requestForm)

			v, ok := binding.Validator.Engine().(*validator.Validate)
			So(ok, ShouldBeTrue)

			handler := gin_util.NewErrorHandler(v)

			handler.HandleBindError(ctx, validBindError)

			So(httpTestRecorder.Code, ShouldEqual, http.StatusBadRequest)
			So(byteBuffer_test_util.BytesBufferToStringOrEmpty(httpTestRecorder.Body), ShouldEqual, validBindErrorResponse)
		})
	})

	Convey("When binding a request body with size parameter", t, func() {
		type TestRequestBody struct {
			Size *int `form:"size" binding:"required,gt=0"`
		}

		var (
			invalidSize            = -1
			validBindErrorResponse = `{"statusCode":400,"error":"Size must be greater than 0"}`
		)

		Convey("With a validation error", func() {
			httpTestRecorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(httpTestRecorder)
			ctx.Request, _ = http.NewRequest(http.MethodGet, fmt.Sprintf("/?size=%v", invalidSize), bytes.NewBuffer([]byte{}))
			var requestBody TestRequestBody

			validBindError := ctx.ShouldBindQuery(&requestBody)

			v, ok := binding.Validator.Engine().(*validator.Validate)
			So(ok, ShouldBeTrue)

			handler := gin_util.NewErrorHandler(v)

			handler.HandleBindError(ctx, validBindError)

			So(httpTestRecorder.Code, ShouldEqual, http.StatusBadRequest)
			So(byteBuffer_test_util.BytesBufferToStringOrEmpty(httpTestRecorder.Body), ShouldEqual, validBindErrorResponse)
		})
	})

	Convey("When validation tag has no registered translation", t, func() {
		type NoTranslateForm struct {
			Name *string `form:"name" binding:"required,customtag"`
		}

		httpTestRecorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(httpTestRecorder)

		v, ok := binding.Validator.Engine().(*validator.Validate)
		So(ok, ShouldBeTrue)

		err := v.RegisterValidation("customtag", func(fl validator.FieldLevel) bool {
			return false
		})
		So(err, ShouldBeNil)

		handler := gin_util.NewErrorHandler(v)

		name := "example"
		ctx.Request, _ = http.NewRequest(http.MethodGet, "/?name="+name, bytes.NewBuffer([]byte{}))

		var form NoTranslateForm
		bindErr := ctx.ShouldBindQuery(&form)
		So(bindErr, ShouldNotBeNil)

		handler.HandleBindError(ctx, bindErr)

		So(httpTestRecorder.Code, ShouldEqual, http.StatusBadRequest)

		body := byteBuffer_test_util.BytesBufferToStringOrEmpty(httpTestRecorder.Body)

		So(body, ShouldContainSubstring, "field validation for 'Name' failed on the 'customtag' tag")
	})

	Convey("HandleBindError with custom validation tag having translation", t, func() {
		type TranslatedForm struct {
			Name *string `form:"name" binding:"required,customtag_translated"`
		}

		httpRecorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(httpRecorder)

		v, ok := binding.Validator.Engine().(*validator.Validate)
		So(ok, ShouldBeTrue)

		// Register custom validation that always fails so error is produced.
		err := v.RegisterValidation("customtag_translated", func(fl validator.FieldLevel) bool { return false })
		So(err, ShouldBeNil)

		handler := gin_util.NewErrorHandler(v)

		// Now register a translation for the custom tag using handler's translator.
		err = v.RegisterTranslation("customtag_translated", handler.GetTranslator(),
			func(utr ut.Translator) error {
				return utr.Add("customtag_translated", "{0} custom translated message", true)
			},
			func(utr ut.Translator, fe validator.FieldError) string {
				msg, _ := utr.T("customtag_translated", fe.Field())
				return msg
			},
		)
		So(err, ShouldBeNil)

		name := "example"
		ctx.Request, _ = http.NewRequest(http.MethodGet, "/?name="+name, bytes.NewBuffer(nil))

		var form TranslatedForm
		bindErr := ctx.ShouldBindQuery(&form)
		So(bindErr, ShouldNotBeNil)

		handler.HandleBindError(ctx, bindErr)

		So(httpRecorder.Code, ShouldEqual, http.StatusBadRequest)
		body := byteBuffer_test_util.BytesBufferToStringOrEmpty(httpRecorder.Body)
		So(body, ShouldEqual, `{"statusCode":400,"error":"Name custom translated message"}`)
	})
}
