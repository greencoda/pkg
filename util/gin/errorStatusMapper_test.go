package gin_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	. "github.com/smartystreets/goconvey/convey"

	gin_util "github.com/greencoda/pkg/util/gin"
	test_util "github.com/greencoda/pkg/util/test/byteBuffer"
)

// Test errors for mapping
var (
	ErrNotFound     = errors.New("not found")
	ErrUnauthorized = errors.New("unauthorized")
	ErrBadRequest   = errors.New("bad request")
)

func Test_NewErrorStatusMapper(t *testing.T) {
	Convey("Given an ErrorHandler", t, func() {
		v, ok := binding.Validator.Engine().(*validator.Validate)
		So(ok, ShouldBeTrue)

		handler := gin_util.NewErrorHandler(v)

		Convey("When creating a new ErrorStatusMapper with default status and mappings", func() {
			defaultStatus := http.StatusInternalServerError
			mappings := []gin_util.ErrorStatusMapping{
				{TargetError: ErrNotFound, StatusCode: http.StatusNotFound},
				{TargetError: ErrUnauthorized, StatusCode: http.StatusUnauthorized},
			}

			mapper := handler.NewErrorStatusMapper().
				WithDefaultStatusCode(defaultStatus).
				WithMappings(mappings...)

			Convey("Then the mapper should be created successfully", func() {
				So(mapper, ShouldNotBeNil)
			})
		})

		Convey("When creating a new ErrorStatusMapper with no mappings", func() {
			defaultStatus := http.StatusBadRequest
			mapper := handler.NewErrorStatusMapper().
				WithDefaultStatusCode(defaultStatus)

			Convey("Then the mapper should be created successfully", func() {
				So(mapper, ShouldNotBeNil)
			})
		})
	})
}

func Test_WithMapping(t *testing.T) {
	Convey("Given an ErrorStatusMapper", t, func() {
		v, ok := binding.Validator.Engine().(*validator.Validate)
		So(ok, ShouldBeTrue)

		handler := gin_util.NewErrorHandler(v)

		mapper := handler.NewErrorStatusMapper()

		Convey("When adding a new mapping", func() {
			newMapping := gin_util.ErrorStatusMapping{
				TargetError: ErrNotFound,
				StatusCode:  http.StatusNotFound,
			}

			result := mapper.WithMappings(newMapping)

			Convey("Then it should return the same mapper instance", func() {
				So(result, ShouldEqual, mapper)
			})
		})

		Convey("When adding multiple mappings", func() {
			mappings := []gin_util.ErrorStatusMapping{
				{TargetError: ErrNotFound, StatusCode: http.StatusNotFound},
				{TargetError: ErrUnauthorized, StatusCode: http.StatusUnauthorized},
			}

			result := mapper.WithMappings(mappings...)

			Convey("Then it should return the same mapper instance", func() {
				So(result, ShouldEqual, mapper)
			})
		})
	})
}

func Test_WithDefaultStatusCode(t *testing.T) {
	Convey("Given an ErrorStatusMapper", t, func() {
		v, ok := binding.Validator.Engine().(*validator.Validate)
		So(ok, ShouldBeTrue)

		handler := gin_util.NewErrorHandler(v)

		mapper := handler.NewErrorStatusMapper()

		Convey("When updating the default status code", func() {
			newDefaultStatus := http.StatusBadRequest
			result := mapper.WithDefaultStatusCode(newDefaultStatus)

			Convey("Then it should return the same mapper instance", func() {
				So(result, ShouldEqual, mapper)
			})
		})
	})
}

func Test_HandleError_WithMappedErrors(t *testing.T) {
	Convey("Given an ErrorStatusMapper with configured mappings", t, func() {
		httpTestRecorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(httpTestRecorder)

		v, ok := binding.Validator.Engine().(*validator.Validate)
		So(ok, ShouldBeTrue)

		handler := gin_util.NewErrorHandler(v)

		mappings := []gin_util.ErrorStatusMapping{
			{TargetError: ErrNotFound, StatusCode: http.StatusNotFound},
			{TargetError: ErrUnauthorized, StatusCode: http.StatusUnauthorized},
		}

		mapper := handler.NewErrorStatusMapper().
			WithMappings(mappings...)

		Convey("When handling a mapped error (NotFound)", func() {
			mapper.HandleError(ctx, ErrNotFound)

			Convey("Then it should use the mapped status code", func() {
				So(httpTestRecorder.Code, ShouldEqual, http.StatusNotFound)
				expectedJSON := `{"statusCode":404,"error":"not found"}`
				So(test_util.BytesBufferToStringOrEmpty(httpTestRecorder.Body), ShouldEqual, expectedJSON)
			})
		})

		Convey("When handling another mapped error (Unauthorized)", func() {
			httpTestRecorder = httptest.NewRecorder()
			ctx, _ = gin.CreateTestContext(httpTestRecorder)

			mapper.HandleError(ctx, ErrUnauthorized)

			Convey("Then it should use the mapped status code", func() {
				So(httpTestRecorder.Code, ShouldEqual, http.StatusUnauthorized)
				expectedJSON := `{"statusCode":401,"error":"unauthorized"}`
				So(test_util.BytesBufferToStringOrEmpty(httpTestRecorder.Body), ShouldEqual, expectedJSON)
			})
		})
	})
}

func Test_HandleError_WithUnmappedErrors(t *testing.T) {
	Convey("Given an ErrorStatusMapper with configured mappings", t, func() {
		httpTestRecorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(httpTestRecorder)

		v, ok := binding.Validator.Engine().(*validator.Validate)
		So(ok, ShouldBeTrue)

		handler := gin_util.NewErrorHandler(v)

		defaultStatus := http.StatusInternalServerError
		mappings := []gin_util.ErrorStatusMapping{
			{TargetError: ErrNotFound, StatusCode: http.StatusNotFound},
		}

		mapper := handler.NewErrorStatusMapper().
			WithDefaultStatusCode(defaultStatus).
			WithMappings(mappings...)

		Convey("When handling an unmapped error", func() {
			unmappedError := errors.New("some random error")
			mapper.HandleError(ctx, unmappedError)

			Convey("Then it should use the default status code", func() {
				So(httpTestRecorder.Code, ShouldEqual, http.StatusInternalServerError)
				expectedJSON := `{"statusCode":500,"error":"some random error"}`
				So(test_util.BytesBufferToStringOrEmpty(httpTestRecorder.Body), ShouldEqual, expectedJSON)
			})
		})

		Convey("When handling an unmapped error with custom default status", func() {
			httpTestRecorder = httptest.NewRecorder()
			ctx, _ = gin.CreateTestContext(httpTestRecorder)

			defaultStatus := http.StatusBadRequest

			customDefaultMapper := handler.NewErrorStatusMapper().
				WithDefaultStatusCode(defaultStatus)

			unmappedError := errors.New("validation failed")
			customDefaultMapper.HandleError(ctx, unmappedError)

			Convey("Then it should use the custom default status code", func() {
				So(httpTestRecorder.Code, ShouldEqual, http.StatusBadRequest)
				expectedJSON := `{"statusCode":400,"error":"validation failed"}`
				So(test_util.BytesBufferToStringOrEmpty(httpTestRecorder.Body), ShouldEqual, expectedJSON)
			})
		})
	})
}

func Test_HandleError_WithWrappedErrors(t *testing.T) {
	Convey("Given an ErrorStatusMapper with configured mappings", t, func() {
		httpTestRecorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(httpTestRecorder)

		v, ok := binding.Validator.Engine().(*validator.Validate)
		So(ok, ShouldBeTrue)

		handler := gin_util.NewErrorHandler(v)

		mappings := []gin_util.ErrorStatusMapping{
			{TargetError: ErrNotFound, StatusCode: http.StatusNotFound},
			{TargetError: ErrBadRequest, StatusCode: http.StatusBadRequest},
		}

		mapper := handler.NewErrorStatusMapper().
			WithMappings(mappings...)

		Convey("When handling a wrapped error that matches a mapping", func() {
			wrappedError := fmt.Errorf("failed to find resource: %w", ErrNotFound)
			mapper.HandleError(ctx, wrappedError)

			Convey("Then it should use the mapped status code for the wrapped error", func() {
				So(httpTestRecorder.Code, ShouldEqual, http.StatusNotFound)
				expectedJSON := `{"statusCode":404,"error":"failed to find resource: not found"}`
				So(test_util.BytesBufferToStringOrEmpty(httpTestRecorder.Body), ShouldEqual, expectedJSON)
			})
		})

		Convey("When handling a deeply wrapped error", func() {
			httpTestRecorder = httptest.NewRecorder()
			ctx, _ = gin.CreateTestContext(httpTestRecorder)

			deeplyWrappedError := fmt.Errorf("service error: %w", fmt.Errorf("validation failed: %w", ErrBadRequest))
			mapper.HandleError(ctx, deeplyWrappedError)

			Convey("Then it should use the mapped status code for the deeply wrapped error", func() {
				So(httpTestRecorder.Code, ShouldEqual, http.StatusBadRequest)
				expectedJSON := `{"statusCode":400,"error":"service error: validation failed: bad request"}`
				So(test_util.BytesBufferToStringOrEmpty(httpTestRecorder.Body), ShouldEqual, expectedJSON)
			})
		})

		Convey("When handling a wrapped error that doesn't match any mapping", func() {
			httpTestRecorder = httptest.NewRecorder()
			ctx, _ = gin.CreateTestContext(httpTestRecorder)

			unmappedError := errors.New("database error")
			wrappedUnmappedError := fmt.Errorf("operation failed: %w", unmappedError)
			mapper.HandleError(ctx, wrappedUnmappedError)

			Convey("Then it should use the default status code", func() {
				So(httpTestRecorder.Code, ShouldEqual, http.StatusInternalServerError)
				expectedJSON := `{"statusCode":500,"error":"operation failed: database error"}`
				So(test_util.BytesBufferToStringOrEmpty(httpTestRecorder.Body), ShouldEqual, expectedJSON)
			})
		})
	})
}

func Test_ErrorStatusMapper_MethodChaining(t *testing.T) {
	Convey("Given an ErrorHandler", t, func() {
		v, ok := binding.Validator.Engine().(*validator.Validate)
		So(ok, ShouldBeTrue)

		handler := gin_util.NewErrorHandler(v)

		Convey("When chaining multiple configuration methods", func() {
			mapper := handler.NewErrorStatusMapper().
				WithMappings(gin_util.ErrorStatusMapping{TargetError: ErrNotFound, StatusCode: http.StatusNotFound}).
				WithMappings(gin_util.ErrorStatusMapping{TargetError: ErrUnauthorized, StatusCode: http.StatusUnauthorized}).
				WithDefaultStatusCode(http.StatusBadRequest)

			httpTestRecorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(httpTestRecorder)

			Convey("Then the final configuration should be applied correctly", func() {
				mapper.HandleError(ctx, ErrNotFound)
				So(httpTestRecorder.Code, ShouldEqual, http.StatusNotFound)

				httpTestRecorder = httptest.NewRecorder()
				ctx, _ = gin.CreateTestContext(httpTestRecorder)

				unmappedError := errors.New("some other error")
				mapper.HandleError(ctx, unmappedError)
				So(httpTestRecorder.Code, ShouldEqual, http.StatusBadRequest)
			})
		})
	})
}

func Test_ErrorStatusMapper_OverrideMappings(t *testing.T) {
	Convey("Given an ErrorStatusMapper with initial mappings", t, func() {
		v, ok := binding.Validator.Engine().(*validator.Validate)
		So(ok, ShouldBeTrue)

		handler := gin_util.NewErrorHandler(v)

		initialMapping := gin_util.ErrorStatusMapping{
			TargetError: ErrNotFound,
			StatusCode:  http.StatusNotFound,
		}

		mapper := handler.NewErrorStatusMapper().
			WithMappings(initialMapping)

		Convey("When overriding an existing mapping", func() {
			overrideMapping := gin_util.ErrorStatusMapping{
				TargetError: ErrNotFound,
				StatusCode:  http.StatusGone,
			}

			mapper.WithMappings(overrideMapping)

			httpTestRecorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(httpTestRecorder)

			mapper.HandleError(ctx, ErrNotFound)

			Convey("Then it should use the new mapping", func() {
				So(httpTestRecorder.Code, ShouldEqual, http.StatusGone)
				expectedJSON := `{"statusCode":410,"error":"not found"}`
				So(test_util.BytesBufferToStringOrEmpty(httpTestRecorder.Body), ShouldEqual, expectedJSON)
			})
		})
	})
}
