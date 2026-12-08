package config_test

import (
	"os"
	"path/filepath"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	config_util "github.com/greencoda/pkg/util/config"
)

type sampleConfig struct {
	AppName string `cfg:"app.name"`
	AppPort int    `cfg:"app.port"`
}

type prefixedConfig struct {
	Name string `cfg:"name"`
	Port int    `cfg:"port"`
}

func writeTempYAML(t *testing.T, content string) string {
	t.Helper()

	var (
		dir  = t.TempDir()
		file = filepath.Join(dir, "config.yaml")
	)

	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		panic(err)
	}

	return file
}

func TestLoadConfigEnv(t *testing.T) {
	Convey("LoadConfigEnv loads environment variables", t, func() {
		t.Setenv("APP_NAME", "env-app")
		t.Setenv("APP_PORT", "9090")

		cfgSet, err := config_util.LoadConfigEnv()
		So(err, ShouldBeNil)
		So(cfgSet, ShouldNotBeNil)
	})
}

func TestLoadConfigYAML(t *testing.T) {
	Convey("LoadConfigYAML loads existing yaml", t, func() {
		file := writeTempYAML(t, "app:\n  name: test-app\n  port: 8080\n")
		cfgSet, err := config_util.LoadConfigYAML(config_util.ConfigFilename(file))
		So(err, ShouldBeNil)
		So(cfgSet, ShouldNotBeNil)
	})

	Convey("LoadConfigYAML returns error for missing file", t, func() {
		cfgSet, err := config_util.LoadConfigYAML(config_util.ConfigFilename("/non/existent/file.yaml"))
		So(err, ShouldNotBeNil)
		So(cfgSet, ShouldBeNil)
	})
}

func TestLoadConfigFromSetWithPrefix(t *testing.T) {
	Convey("Successfully decodes without prefix", t, func() {
		file := writeTempYAML(t, "app:\n  name: sample\n  port: 9000\n")
		cfgSet, err := config_util.LoadConfigYAML(config_util.ConfigFilename(file))
		So(err, ShouldBeNil)

		cfg, err := config_util.LoadConfigFromSetWithPrefix[sampleConfig](cfgSet, "")
		So(err, ShouldBeNil)
		So(cfg, ShouldNotBeNil)
		So(cfg.AppName, ShouldEqual, "sample")
		So(cfg.AppPort, ShouldEqual, 9000)
	})

	Convey("Successfully decodes with prefix", t, func() {
		file := writeTempYAML(t, "myapp:\n  name: prefixed\n  port: 1234\n")
		cfgSet, err := config_util.LoadConfigYAML(config_util.ConfigFilename(file))
		So(err, ShouldBeNil)

		cfg, err := config_util.LoadConfigFromSetWithPrefix[prefixedConfig](cfgSet, "myapp")
		So(err, ShouldBeNil)
		So(cfg.Name, ShouldEqual, "prefixed")
		So(cfg.Port, ShouldEqual, 1234)
	})

	Convey("Nil config set returns ErrNoConfigSet", t, func() {
		cfg, err := config_util.LoadConfigFromSetWithPrefix[prefixedConfig](nil, "whatever")
		So(err, ShouldEqual, config_util.ErrNoConfigSet)
		So(cfg, ShouldBeNil)
	})

	Convey("Strict decode fails on invalid type (int parse)", t, func() {
		file := writeTempYAML(t, "app:\n  name: test\n  port: not-an-int\n")
		cfgSet, err := config_util.LoadConfigYAML(config_util.ConfigFilename(file))
		So(err, ShouldBeNil)

		cfg, err := config_util.LoadConfigFromSetWithPrefix[sampleConfig](cfgSet, "")
		So(err, ShouldNotBeNil)
		So(cfg, ShouldBeNil)
	})
}
