.PHONY: build run test lint migrate seed docker-build docker-up swagger clean setup check coverage-check

# Application
APP_NAME=nexora-api
BUILD_DIR=bin

# Code quality settings
MIN_COVERAGE=89

# Version info (can be overridden via environment)
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME ?= $(shell date -u '+%Y-%m-%dT%H:%M:%SZ')
GIT_COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# Build flags
LDFLAGS=-ldflags="-w -s -X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME) -X main.GitCommit=$(GIT_COMMIT)"

# Setup development environment (installs git hooks)
setup:
	@chmod +x scripts/setup.sh
	@./scripts/setup.sh

# Build the application
build:
	@echo "Building $(APP_NAME) $(VERSION)..."
	@go build $(LDFLAGS) -o $(BUILD_DIR)/$(APP_NAME) ./cmd/api

# Run the application
run:
	@go run ./cmd/api/main.go

# Run with hot reload (requires air)
dev:
	@air

# Run tests
test:
	@go test -v -race -cover ./...

# Run tests with coverage report
test-coverage:
	@go test -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@go tool cover -func=coverage.out | tail -1
	@echo "Coverage report generated: coverage.html"

# Check coverage meets minimum requirement ($(MIN_COVERAGE)%)
coverage-check:
	@echo "Checking code coverage (minimum: $(MIN_COVERAGE)%)..."
	@go test -coverprofile=coverage.out ./... > /dev/null 2>&1 || (echo "Tests failed!" && exit 1)
	@COVERAGE=$$(go tool cover -func=coverage.out | grep total | awk '{print $$3}' | sed 's/%//'); \
	rm -f coverage.out; \
	if [ -z "$$COVERAGE" ]; then \
		echo "⚠️  No coverage data"; \
	elif [ $$(echo "$$COVERAGE >= $(MIN_COVERAGE)" | bc -l) -eq 1 ]; then \
		echo "✅ Coverage: $${COVERAGE}% (minimum: $(MIN_COVERAGE)%)"; \
	else \
		echo "❌ Coverage: $${COVERAGE}% is below minimum $(MIN_COVERAGE)%"; \
		exit 1; \
	fi

# Run linter
lint:
	@go run github.com/golangci/golangci-lint/cmd/golangci-lint@v1.64.5 run ./...

# Run all checks (lint + test + coverage)
check: lint test coverage-check
	@echo "✅ All checks passed!"

# Format code
fmt:
	@go fmt ./...
	@goimports -w .

# Tidy dependencies
tidy:
	@go mod tidy

# Download dependencies
deps:
	@go mod download

# Database migrations (GORM)
migrate:
	@echo "Running database migrations..."
	@go run cmd/migrate/main.go -migrate

migrate-down:
	@echo "Rolling back migrations..."
	@go run cmd/migrate/main.go -migrate-down

# Seed database
seed:
	@echo "Seeding database..."
	@go run cmd/migrate/main.go -seed

# Fresh migration (drop all + migrate + seed)
migrate-fresh:
	@echo "Running fresh migration..."
	@go run cmd/migrate/main.go -fresh

# Migrate and seed
setup-db:
	@echo "Setting up database..."
	@go run cmd/migrate/main.go -migrate -seed

# Generate Swagger documentation
swagger:
	@swag init -g cmd/api/main.go -o api/docs
	@echo "Swagger docs generated in api/docs/"

# Docker commands
docker-build:
	@docker build -t $(APP_NAME):latest -f deployments/docker/Dockerfile .

docker-up:
	@docker-compose -f deployments/docker/docker-compose.yml up -d

docker-down:
	@docker-compose -f deployments/docker/docker-compose.yml down

docker-logs:
	@docker-compose -f deployments/docker/docker-compose.yml logs -f

# Clean build artifacts
clean:
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html
	@echo "Cleaned build artifacts"

# Install development tools
install-tools:
	@go install github.com/air-verse/air@latest
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@go install github.com/swaggo/swag/cmd/swag@latest
	@go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	@go install golang.org/x/tools/cmd/goimports@latest
	@echo "Development tools installed"

# Show help
help:
	@echo "Available commands:"
	@echo "  make build          - Build the application"
	@echo "  make run            - Run the application"
	@echo "  make dev            - Run with hot reload"
	@echo "  make test           - Run tests"
	@echo "  make test-coverage  - Run tests with coverage"
	@echo "  make lint           - Run linter"
	@echo "  make fmt            - Format code"
	@echo "  make tidy           - Tidy dependencies"
	@echo "  make deps           - Download dependencies"
	@echo "  make migrate        - Run database migrations"
	@echo "  make migrate-down   - Rollback database migrations"
	@echo "  make migrate-fresh  - Fresh migration (drop + migrate + seed)"
	@echo "  make seed           - Seed database"
	@echo "  make setup-db       - Migrate and seed database"
	@echo "  make swagger        - Generate Swagger docs"
	@echo "  make docker-build   - Build Docker image"
	@echo "  make docker-up      - Start Docker containers"
	@echo "  make docker-down    - Stop Docker containers"
	@echo "  make clean          - Clean build artifacts"
	@echo "  make install-tools  - Install development tools"

