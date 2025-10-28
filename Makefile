.PHONY: build run test clean docker-build docker-run swagger

# Build the application
build:
	go build -o bin/nbf-api ./cmd/server

# Run the application
run:
	go run ./cmd/server

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -rf bin/

# Install dependencies
deps:
	go mod download
	go mod tidy

# Generate swagger documentation
swagger:
	swag init -g cmd/server/main.go -o docs

# Docker commands
docker-build:
	docker build -t nbf-api .

docker-run:
	docker-compose up -d

docker-stop:
	docker-compose down

docker-logs:
	docker-compose logs -f api

# Database commands
db-migrate:
	go run ./cmd/server # This will auto-migrate on startup

# Development commands
dev:
	air # Requires air for hot reloading: go install github.com/cosmtrek/air@latest

# Linting
lint:
	golangci-lint run

# Format code
fmt:
	go fmt ./...

# Security check
security:
	gosec ./...

# Generate mocks (if using mockery)
mocks:
	mockery --all --output=mocks