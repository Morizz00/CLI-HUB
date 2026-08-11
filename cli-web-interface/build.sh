#!/bin/bash

# Build script for CLI Web Interface
set -e

echo "🚀 Building CLI Web Interface..."

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if Go is installed
if ! command -v go &> /dev/null; then
    print_error "Go is not installed. Please install Go 1.21 or later."
    exit 1
fi

# Check Go version
GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
REQUIRED_VERSION="1.21"

if [ "$(printf '%s\n' "$REQUIRED_VERSION" "$GO_VERSION" | sort -V | head -n1)" != "$REQUIRED_VERSION" ]; then
    print_error "Go version $GO_VERSION is too old. Please install Go $REQUIRED_VERSION or later."
    exit 1
fi

print_status "Go version: $GO_VERSION"

# Build all CLI tools first
print_status "Building CLI tools..."

# List of CLI tools to build
TOOLS=(
    "budget-tracker"
    "codebase-analyzer"
    "git-commit-analyzer"
    "go-reminder"
    "go-stock-scraper"
    "leet-helper"
    "Quiz-App"
    "website-status-checker"
    "mailchecker"
)

# Build each tool
for tool in "${TOOLS[@]}"; do
    if [ -d "../$tool" ]; then
        print_status "Building $tool..."
        cd "../$tool"
        
        # Build the tool
        if go build -o "$tool" .; then
            print_status "✅ $tool built successfully"
        else
            print_warning "❌ Failed to build $tool"
        fi
        
        cd "../cli-web-interface"
    else
        print_warning "Directory ../$tool not found, skipping..."
    fi
done

# Build the web interface
print_status "Building web interface..."
if go build -o cli-web-interface .; then
    print_status "✅ Web interface built successfully"
else
    print_error "❌ Failed to build web interface"
    exit 1
fi

# Create necessary directories
mkdir -p data logs

print_status "🎉 Build completed successfully!"
print_status "Run './cli-web-interface' to start the web interface"
print_status "Or use 'docker-compose up' to run with Docker"
