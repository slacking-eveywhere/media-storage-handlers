.PHONY: build run clean test fmt lint

# Build the application
build:
	go build -o bin/media-storage-handler .

# Run the application
run: build
	./bin/media-storage-handler

# Clean build artifacts
clean:
	rm -rf bin/
	rm -rf tmp/

# Run tests
test:
	go test ./...

# Format code
fmt:
	gofmt -w .

# Lint code
lint:
	golint ./...

# Install dependencies
deps:
	go mod download
	go mod tidy
