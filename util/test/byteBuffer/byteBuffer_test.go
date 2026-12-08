package test_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"

	. "github.com/smartystreets/goconvey/convey"

	byteBuffer_test_util "github.com/greencoda/pkg/util/test/byteBuffer"
	mock_byteBuffer_test_util "github.com/greencoda/pkg/util/test/byteBuffer/mock"
)

func Test_BytesBufferToStringOrEmpty(t *testing.T) {
	Convey("With a non-empty buffer", t, func() {
		var (
			testText    = `Test`
			bytesBuffer = bytes.NewBufferString(testText)
		)

		output := byteBuffer_test_util.BytesBufferToStringOrEmpty(bytesBuffer)

		So(output, ShouldEqual, testText)
	})

	Convey("With an empty buffer", t, func() {
		bytesBuffer := bytes.NewBuffer([]byte{})

		output := byteBuffer_test_util.BytesBufferToStringOrEmpty(bytesBuffer)

		So(output, ShouldEqual, "")
	})

	Convey("With an nil buffer", t, func() {
		var (
			mockByteBuffer mock_byteBuffer_test_util.MockReader
			testError      = errors.New("test error")
		)

		mockByteBuffer.On("Read", mock.Anything).Return(0, testError)

		output := byteBuffer_test_util.BytesBufferToStringOrEmpty(&mockByteBuffer)

		So(output, ShouldEqual, "")
	})

	Convey("When reading a buffer twice", t, func() {
		var (
			testText    = `Test`
			bytesBuffer = bytes.NewBufferString(testText)
		)

		output1 := byteBuffer_test_util.BytesBufferToStringOrEmpty(bytesBuffer)
		output2 := byteBuffer_test_util.BytesBufferToStringOrEmpty(bytesBuffer)

		So(output1, ShouldEqual, "Test")
		So(output2, ShouldEqual, "")
	})
}
