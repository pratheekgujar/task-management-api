# Task Management API Makefile

.PHONY: help build run test test-verbose test-coverage clean install docker-build docker-run docker-stop

# Default target
help:
	@echo "Task Management API - Available commands:"
	@echo "  make build          - Build the application binary"
	@echo "  make run            - Run the application"
	@echo "  make test           - Run all tests"
	@echo "  make test-verbose   - Run tests with verbose output"
	@echo "  make test-coverage  - Run tests with coverage report"
	@echo "  make clean          - Remove build artifacts"
	@echo "  make install        - Install dependencies"
	@echo "  make docker-build   - Build Docker image"
	@echo "  make docker-run     - Run Docker container"
	@echo "  make docker-stop    - Stop Docker container"
	@echo "  make docker-compose-up   - Start with docker-compose"
	@echo "  make docker-compose-down - Stop docker-compose"

# Build the application
build:
	@echo "Building application..."
	go build -o task-api cmd/api/main.go
	@echo "Build complete: ./task-api"

# Run the application
run:
	@echo "Starting Task Management API..."
	go run cmd/api/main.go

# Run all tests
test:
	@echo "Running tests..."
	go test ./...

# Run tests with verbose output
test-verbose:
	@echo "Running tests (verbose)..."
	go test ./... -v

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -f task-api
	rm -f coverage.out coverage.html
	@echo "Clean complete"

# Install dependencies
install:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy
	@echo "Dependencies installed"

# Docker commands
docker-build:
	@echo "Building Docker image..."
	docker build -t task-management-api:latest .
	@echo "Docker image built successfully"

docker-run:
	@echo "Running Docker container..."
	docker run -d -p 8080:8080 --name task-api task-management-api:latest
	@echo "Container started at http://localhost:8080"

docker-stop:
	@echo "Stopping Docker container..."
	docker stop task-api || true
	docker rm task-api || true
	@echo "Container stopped"

docker-compose-up:
	@echo "Starting with docker-compose..."
	docker-compose up -d
	@echo "Application started at http://localhost:8080"

docker-compose-down:
	@echo "Stopping docker-compose..."
	docker-compose down
	@echo "Application stopped"