.PHONY: build run test clean swagger deps

# Build the application
build:
	go build -o bin/outstation main.go

# Run the application
run:
	go run main.go

# Run tests
# Test commands
test:
	go test ./tests/... -v

test-coverage:
	go test ./tests/... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html

test-controllers:
	go test ./tests/controllers -v

test-integration:
	go test ./tests/integration -v

test-benchmark:
	go test ./tests/... -bench=. -v

# Clean test artifacts
clean-test:
	del coverage.out coverage.html

# Run all tests with race detection
test-race:
	go test ./tests/... -race -v

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f *.db

# Generate Swagger documentation
swagger:
	swag init

# Install dependencies
deps:
	go mod tidy
	go mod download

# Install development tools
dev-deps:
	go install github.com/swaggo/swag/cmd/swag@latest

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Run application in development mode
dev: swagger
	go run main.go

# Build for production
prod-build:
	CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/outstation main.go