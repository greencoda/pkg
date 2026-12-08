package app

import (
	"flag"
	"fmt"
	"sort"
	"strings"
)

type Selector struct {
	appMap     map[string]func()
	defaultApp string
}

type SelectorParams struct {
	AppMap     map[string]func()
	DefaultApp string
}

func NewSelector(params SelectorParams) *Selector {
	if params.DefaultApp != "" {
		if _, ok := params.AppMap[params.DefaultApp]; !ok {
			panic(fmt.Sprintf("default app %s not found in app map", params.DefaultApp))
		}
	}

	return &Selector{
		appMap:     params.AppMap,
		defaultApp: params.DefaultApp,
	}
}

func (s *Selector) Start(appName string) error {
	if len(appName) == 0 {
		appName = s.defaultApp
	}

	appFunction, ok := s.appMap[appName]
	if !ok {
		return fmt.Errorf("app %s not found", appName)
	}

	appFunction()

	return nil
}

func (s *Selector) AppNames() []string {
	var appNames []string

	for appName := range s.appMap {
		appNames = append(appNames, appName)
	}

	sort.Strings(appNames)

	return appNames
}

// Flag defines a string flag with specified name, default value from the selector's app names
func (s *Selector) Flag(name string) *string {
	return flag.String(name, s.defaultApp, strings.Join(s.AppNames(), "|"))
}
