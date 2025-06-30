#!/bin/bash

# Setup script for Podman development environment

echo "Setting up Podman development environment for go-bridge..."

# Check if podman is installed
if ! command -v podman &> /dev/null; then
    echo "❌ Podman is not installed. Please install Podman first:"
    echo "   macOS: brew install podman"
    echo "   Linux: Follow instructions at https://podman.io/getting-started/installation"
    exit 1
fi

echo "✅ Podman is installed: $(podman --version)"

# Check if podman-compose is installed
if ! command -v podman-compose &> /dev/null; then
    echo "❌ podman-compose is not installed. Installing..."
    if command -v pip3 &> /dev/null; then
        pip3 install podman-compose
    elif command -v pip &> /dev/null; then
        pip install podman-compose
    else
        echo "❌ pip is not available. Please install Python and pip first."
        exit 1
    fi
fi

echo "✅ podman-compose is installed: $(podman-compose --version)"

# Initialize podman machine (for macOS)
if [[ "$OSTYPE" == "darwin"* ]]; then
    echo "🖥️  macOS detected. Initializing Podman machine..."
    if ! podman machine list | grep -q "podman-machine-default"; then
        podman machine init
    fi
    
    if ! podman machine list | grep -q "Running"; then
        echo "🚀 Starting Podman machine..."
        podman machine start
    fi
fi

echo "✅ Podman setup complete!"
echo ""
echo "You can now run:"
echo "  make up          # Start the services"
echo "  make podman-tests # Run integration tests"
echo "  make down        # Stop the services" 