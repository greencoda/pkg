package config

type EnvFilenameList []string

func NewEnvFilenameList(envfileNames ...string) EnvFilenameList {
	return EnvFilenameList(envfileNames)
}
