#!/bin/bash

echo "🚀 Setting up June TV Signaling Server (Go)"

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21 or higher first."
    echo "   Download from: https://golang.org/dl/"
    exit 1
fi

# Check Go version
GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
REQUIRED_VERSION="1.21"

if [ "$(printf '%s\n' "$REQUIRED_VERSION" "$GO_VERSION" | sort -V | head -n1)" != "$REQUIRED_VERSION" ]; then
    echo "❌ Go version $GO_VERSION is too old. Please install Go $REQUIRED_VERSION or higher."
    exit 1
fi

echo "✅ Go version $GO_VERSION detected"

# Install dependencies
echo "📦 Installing dependencies..."
go mod tidy
go mod download

if [ $? -eq 0 ]; then
    echo "✅ Dependencies installed successfully"
else
    echo "❌ Failed to install dependencies"
    exit 1
fi

# Build the server
echo "🔨 Building the server..."
go build -o june-signaling-server main.go

if [ $? -eq 0 ]; then
    echo "✅ Server built successfully"
    echo "🎯 Binary created: june-signaling-server"
else
    echo "❌ Build failed"
    exit 1
fi

# Install Air for development (optional)
echo "📥 Installing Air for hot reload (optional)..."
go install github.com/cosmtrek/air@latest

if [ $? -eq 0 ]; then
    echo "✅ Air installed successfully"
    echo "🔄 You can now use 'make dev' for development with hot reload"
else
    echo "⚠️  Air installation failed, but this is optional"
fi

echo ""
echo "🎉 Setup complete! You can now:"
echo "   • Run the server: make run"
echo "   • Development mode: make dev"
echo "   • Build only: make build"
echo "   • Clean build: make clean"
echo ""
echo "📖 For more information, see README.md"
