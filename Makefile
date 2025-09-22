.PHONY: build run-server run-publisher run-subscriber test clean docker-build

# Build all binaries
build:
	@echo "Building binaries..."
	@go build -o bin/server ./cmd/server
	@go build -o bin/publisher ./cmd/publisher
	@go build -o bin/subscriber ./cmd/subscriber

# Run the server
run-server: build
	@echo "Starting server..."
	@./bin/server

# Run the publisher
run-publisher: build
	@echo "Starting publisher..."
	@./bin/publisher

# Run the subscriber
run-subscriber: build
	@echo "Starting subscriber..."
	@./bin/subscriber

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf bin/

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	@docker build -f docker/Dockerfile -t pubsub-app .

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

# Run linter
lint:
	@echo "Running linter..."
	@golangci-lint run

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# Run all quality checks
check: fmt lint test

# Development setup
dev-setup:
	@echo "Setting up development environment..."
	@go mod download
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Run full demo (server + publisher + subscriber in background)
demo: build
	@echo "Running full demo..."
	@./bin/server &
	@sleep 2
	@./bin/subscriber &
	@sleep 2
	@./bin/publisher
	@pkill -f "./bin/server" || true
	@pkill -f "./bin/subscriber" || true