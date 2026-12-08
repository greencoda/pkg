package zerolog_test

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/rs/zerolog"

	. "github.com/smartystreets/goconvey/convey"

	zerolog_util "github.com/greencoda/pkg/util/zerolog"
)

func TestFixedLevelLogger(t *testing.T) {
	Convey("NewFixedLevelLogger and Write", t, func() {
		Convey("implements io.Writer", func() {
			buf := &bytes.Buffer{}
			logger := zerolog.New(buf)
			var _ io.Writer = zerolog_util.NewFixedLevelLogger(zerolog.InfoLevel, logger)
		})

		Convey("writes a debug log message and returns len(p)", func() {
			buf := &bytes.Buffer{}
			logger := zerolog.New(buf).Level(zerolog.DebugLevel)
			w := zerolog_util.NewFixedLevelLogger(zerolog.InfoLevel, logger)

			payload := []byte("hello")
			n, err := w.Write(payload)

			So(err, ShouldBeNil)
			So(n, ShouldEqual, len(payload))

			out := strings.TrimSpace(buf.String())
			So(out, ShouldNotBeBlank)

			var entry map[string]any
			So(json.Unmarshal([]byte(out), &entry), ShouldBeNil)
			So(entry["level"], ShouldEqual, "debug")
			So(entry["message"], ShouldEqual, "hello")
		})

		Convey("ignores the provided fixed level", func() {
			buf := &bytes.Buffer{}
			logger := zerolog.New(buf).Level(zerolog.DebugLevel)
			w := zerolog_util.NewFixedLevelLogger(zerolog.ErrorLevel, logger)

			_, err := w.Write([]byte("oops"))
			So(err, ShouldBeNil)

			out := strings.TrimSpace(buf.String())
			So(out, ShouldNotBeBlank)

			var entry map[string]any
			So(json.Unmarshal([]byte(out), &entry), ShouldBeNil)
			So(entry["level"], ShouldEqual, "debug")
			So(entry["message"], ShouldEqual, "oops")
		})
	})
}
