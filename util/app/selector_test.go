package app_test

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	app_util "github.com/greencoda/pkg/util/app"
)

func Test_NewSelector(t *testing.T) {
	Convey("When building a new Selector", t, func() {
		Convey("When the default app can be found in the app map", func() {
			appSelector := app_util.NewSelector(
				app_util.SelectorParams{
					AppMap: map[string]func(){
						"api": func() {},
					},
					DefaultApp: "api",
				},
			)

			Convey("Then the AppSelector should be empty", func() {
				So(appSelector, ShouldNotBeNil)
			})
		})

		Convey("When the default app can not be found in the app map", func() {
			So(func() {
				_ = app_util.NewSelector(
					app_util.SelectorParams{
						AppMap: map[string]func(){
							"api": func() {},
						},
						DefaultApp: "daemon",
					},
				)
			}, ShouldPanicWith, "default app daemon not found in app map")
		})
	})
}

func Test_Start(t *testing.T) {
	Convey("With a valid Selector", t, func() {
		var (
			result      string
			appSelector = app_util.NewSelector(
				app_util.SelectorParams{
					AppMap: map[string]func(){
						"api1": func() {
							result = "api1 was started"
						},
						"api2": func() {
							result = "api2 was started"
						},
					},
					DefaultApp: "api1",
				},
			)
		)

		Convey("When running the default app", func() {
			err := appSelector.Start("")

			So(err, ShouldBeNil)
			So(result, ShouldEqual, "api1 was started")
		})

		Convey("When running an existing app", func() {
			err := appSelector.Start("api2")

			So(err, ShouldBeNil)
			So(result, ShouldEqual, "api2 was started")
		})

		Convey("When running a nonexistent app", func() {
			err := appSelector.Start("nonexistent")

			So(err, ShouldNotBeNil)
			So(result, ShouldBeEmpty)
		})
	})
}

func Test_AppNames(t *testing.T) {
	Convey("With a valid Selector", t, func() {
		appSelector := app_util.NewSelector(
			app_util.SelectorParams{
				AppMap: map[string]func(){
					"api1": func() {},
					"api2": func() {},
				},
				DefaultApp: "api1",
			},
		)

		Convey("When getting the app names", func() {
			appNames := appSelector.AppNames()

			So(appNames, ShouldResemble, []string{"api1", "api2"})
		})
	})
}

func Test_Flag(t *testing.T) {
	Convey("With a valid Selector", t, func() {
		appSelector := app_util.NewSelector(
			app_util.SelectorParams{
				AppMap: map[string]func(){
					"api1": func() {},
					"api2": func() {},
				},
				DefaultApp: "api1",
			},
		)

		Convey("When getting the flag", func() {
			flag := appSelector.Flag("app")

			So(*flag, ShouldEqual, "api1")
		})
	})
}
