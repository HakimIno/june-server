.PHONY: build run clean deps test

# Build the server
build:
	@echo "🔨 Building signaling server..."
	go build -o june-signaling-server main.go
	@echo "✅ Build complete!"

# Run the server
run: build
	@echo "🚀 Starting signaling server..."
	./june-signaling-server

# Run in development mode with hot reload
dev:
	@echo "🔄 Starting in development mode..."
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "⚠️  Air not found. Install with: go install github.com/cosmtrek/air@latest"; \
		go run main.go; \
	fi

# Install dependencies
deps:
	@echo "📦 Installing dependencies..."
	go mod tidy
	go mod download
	@echo "✅ Dependencies installed!"

# Clean build artifacts
clean:
	@echo "🧹 Cleaning build artifacts..."
	rm -f june-signaling-server
	@echo "✅ Clean complete!"

# Run tests
test:
	@echo "🧪 Running tests..."
	go test ./...
	@echo "✅ Tests complete!"

# Install air for hot reload (optional)
install-air:
	@echo "📥 Installing Air for hot reload..."
	go install github.com/cosmtrek/air@latest
	@echo "✅ Air installed!"

# Show help
help:
	@echo "Available commands:"
	@echo "  build       - Build the server"
	@echo "  run         - Build and run the server"
	@echo "  dev         - Run in development mode with hot reload"
	@echo "  deps        - Install dependencies"
	@echo "  clean       - Clean build artifacts"
	@echo "  test        - Run tests"
	@echo "  install-air - Install Air for hot reload"
	@echo "  help        - Show this help message"
