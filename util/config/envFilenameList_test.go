package config_test

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	config_util "github.com/greencoda/pkg/util/config"
)

func TestNewEnvFilenameList(t *testing.T) {
	Convey("When NewEnvFilenameList is called", t, func() {
		envFilenameList := config_util.NewEnvFilenameList(".a.env", ".b.env")

		So(envFilenameList, ShouldResemble, config_util.EnvFilenameList{".a.env", ".b.env"})
	})
}
