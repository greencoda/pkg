TEST_PACKAGES := `go list ./... | tr '\n' ' '`

_default:
  @just --choose

[group('setup')]
deps:
  go mod tidy
  go mod vendor

[group('test')]
test:
  @echo "Running tests..."
  @go test {{TEST_PACKAGES}} -cover

[group('test')]
test-cover:
  go test {{TEST_PACKAGES}} -cover -coverprofile=coverage.out && go tool cover -html=coverage.out

[group('test')]
lint:
  golangci-lint run
