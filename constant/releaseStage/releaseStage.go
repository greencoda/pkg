package releaseStage

type ReleaseStage string

const (
	LOCAL       ReleaseStage = "local"
	DEVELOPMENT ReleaseStage = "development"
	STAGING     ReleaseStage = "staging"
	PRODUCTION  ReleaseStage = "production"
)
