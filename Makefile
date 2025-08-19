.PHONY: build test run clean coverage lint help

# Variables
SERVICE_NAME=users
BINARY_NAME=users-service
PORT?=8080
BCRYPT_COST?=12

# Default target
help:
	@echo "Available targets:"
	@echo "  build     - Compile the service"
	@echo "  test      - Run all tests"
	@echo "  run       - Run the service (PORT=$(PORT))"
	@echo "  coverage  - Run tests with coverage report"
	@echo "  lint      - Run linting tools"
	@echo "  clean     - Clean build artifacts"
	@echo "  help      - Show this help message"
	@echo ""
	@echo "Environment variables:"
	@echo "  PORT         - Server port (default: 8080)"
	@echo "  BCRYPT_COST  - Bcrypt cost factor (default: 12)"

# Build the service
build:
	@echo "Building $(BINARY_NAME)..."
	@go mod tidy
	@go build -o $(BINARY_NAME) ./cmd/$(SERVICE_NAME)
	@echo "Build complete: $(BINARY_NAME)"

# Run all tests
test:
	@echo "Running tests..."
	@go test -v ./...
	@echo "All tests passed!"

# Run tests with coverage
coverage:
	@echo "Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"
	@go tool cover -func=coverage.out | grep total

# Run the service
run:
	@echo "Starting $(SERVICE_NAME) service on port $(PORT)..."
	@echo "Health check: http://localhost:$(PORT)/healthz"
	@echo "Register endpoint: http://localhost:$(PORT)/v1/users/register"
	@echo "Press Ctrl+C to stop"
	@PORT=$(PORT) BCRYPT_COST=$(BCRYPT_COST) go run ./cmd/$(SERVICE_NAME)

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -f $(BINARY_NAME)
	@rm -f coverage.out coverage.html
	@go clean
	@echo "Clean complete"

# Lint the code
lint:
	@echo "Running linting..."
	@go fmt ./...
	@go vet ./...
	@echo "Linting complete"

# Quick development cycle
dev: clean lint test build
	@echo "Development build complete"

# Install and run
install-and-run: build
	@echo "Installing and running $(BINARY_NAME)..."
	@PORT=$(PORT) BCRYPT_COST=$(BCRYPT_COST) ./$(BINARY_NAME)

# Test specific packages
test-validation:
	@echo "Testing validation package..."
	@go test -v ./internal/validation/...

test-http:
	@echo "Testing HTTP handlers..."
	@go test -v ./internal/http/...

test-store:
	@echo "Testing store package..."
	@go test -v ./internal/store/...

# Run a quick smoke test
smoke-test: build
	@echo "Running smoke test..."
	@./$(BINARY_NAME) &
	@sleep 2
	@curl -f http://localhost:$(PORT)/healthz || (echo "Health check failed" && exit 1)
	@echo "Smoke test passed"
	@pkill -f $(BINARY_NAME) || true

# Docker targets (for future use)
docker-build:
	@echo "Building Docker image..."
	@docker build -t $(SERVICE_NAME):latest .

docker-run:
	@echo "Running Docker container..."
	@docker run -p $(PORT):8080 -e PORT=8080 -e BCRYPT_COST=$(BCRYPT_COST) $(SERVICE_NAME):latest