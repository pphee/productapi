.PHONY: deps run build test test-unit test-integration test-component swagger mock lint

# Install CLI tools (run once)
install-tools:
	go install github.com/swaggo/swag/cmd/swag@latest
	go install github.com/vektra/mockery/v2@latest

# Download / tidy modules
deps:
	go mod tidy

# Generate Swagger docs (overwrites docs/)
swagger:
	swag init -g cmd/main.go -o docs

# Regenerate mocks from interfaces
mock:
	mockery

# Run service locally (requires running postgres)
run: swagger
	go run ./cmd/main.go

# Build binary
build: swagger
	go build -o bin/server ./cmd/main.go

# All tests
test:
	go test ./...

# Unit tests only (no Docker required)
test-unit:
	go test ./usecase/... ./handler/... ./dto/...

# Repository integration tests (requires Docker)
test-integration:
	go test ./repository/...

# Component / E2E tests (requires Docker)
test-component:
	go test ./test/...

# Lint (requires golangci-lint)
lint:
	golangci-lint run ./...
