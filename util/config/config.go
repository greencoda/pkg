package config

import (
	"errors"

	"github.com/greencoda/confiq"

	env_loader "github.com/greencoda/confiq/loaders/env"
	yaml_loader "github.com/greencoda/confiq/loaders/yaml"
)

var ErrNoConfigSet = errors.New("configSet is nil")

type ConfigFilename string

func LoadConfigEnv() (*confiq.ConfigSet, error) {
	return newConfigSetFromContainer(env_loader.Load().FromEnvironment())
}

func LoadConfigYAML(configFilename ConfigFilename) (*confiq.ConfigSet, error) {
	return newConfigSetFromContainer(yaml_loader.Load().FromFile(string(configFilename)))
}

func LoadConfigFromSetWithPrefix[Config any](configSet *confiq.ConfigSet, prefix string) (*Config, error) {
	if configSet == nil {
		return nil, ErrNoConfigSet
	}

	var (
		config        = new(Config)
		decodeOptions = confiq.DecodeOptions{
			confiq.AsStrict(),
		}
	)

	if prefix != "" {
		decodeOptions = append(decodeOptions, confiq.FromPrefix(prefix))
	}

	err := configSet.Decode(config, decodeOptions...)
	if err != nil && !errors.Is(err, confiq.ErrNoTargetFieldsAreSet) {
		return nil, err
	}

	return config, nil
}

// Helpers

func newConfigSetFromContainer(container confiq.IValueContainer) (*confiq.ConfigSet, error) {
	configSet := confiq.New()

	if err := configSet.Load(container); err != nil {
		return nil, err
	}

	return configSet, nil
}
