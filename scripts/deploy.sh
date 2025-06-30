#!/bin/bash

# Go Bridge Deployment Script
# Usage: ./scripts/deploy.sh [dev|prod|test]

set -e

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

# Check if Podman is available
check_podman() {
    if ! command -v podman &> /dev/null; then
        print_error "Podman is not installed. Please install Podman first."
        exit 1
    fi
    print_status "Podman is available"
}

# Development deployment
deploy_dev() {
    print_status "Deploying development environment..."
    
    # Check if dev.env exists
    if [ ! -f "dev.env" ]; then
        print_error "dev.env file not found. Please create it first."
        exit 1
    fi
    
    # Build and start with podman-compose
    make podman
    make up
    
    print_status "Development environment deployed!"
    print_status "WebSocket available at: ws://localhost:8080/ws"
    print_status "Health check: http://localhost:8080/healthz"
}

# Production deployment
deploy_prod() {
    print_status "Deploying production environment..."
    
    # Check if prod.env exists
    if [ ! -f "prod.env" ]; then
        print_warning "prod.env not found. Creating from template..."
        cp prod.env.example prod.env
        print_warning "Please edit prod.env with your production values!"
        exit 1
    fi
    
    # Build production image
    make podman-prod
    
    # Stop existing container if running
    if podman ps -q -f name=go-bridge-prod | grep -q .; then
        print_status "Stopping existing container..."
        podman stop go-bridge-prod
        podman rm go-bridge-prod
    fi
    
    # Run production container
    podman run -d \
        --name go-bridge-prod \
        -p 8080:8080 \
        --env-file prod.env \
        --restart unless-stopped \
        go-bridge:prod
    
    print_status "Production environment deployed!"
    print_status "Container name: go-bridge-prod"
    print_status "WebSocket available at: ws://localhost:8080/ws"
    print_status "Health check: http://localhost:8080/healthz"
    
    # Show logs
    print_status "Showing logs (Ctrl+C to exit):"
    podman logs -f go-bridge-prod
}

# Test deployment
deploy_test() {
    print_status "Running integration tests..."
    
    # Run tests
    make podman-tests
    
    print_status "Tests completed!"
}

# Cleanup
cleanup() {
    print_status "Cleaning up..."
    
    # Stop and remove containers
    if podman ps -q -f name=go-bridge-prod | grep -q .; then
        podman stop go-bridge-prod
        podman rm go-bridge-prod
    fi
    
    # Stop podman-compose
    make down
    
    print_status "Cleanup completed!"
}

# Show status
status() {
    print_status "Checking deployment status..."
    
    echo "=== Podman Containers ==="
    podman ps -a --filter name=go-bridge
    
    echo "=== Podman Compose ==="
    podman-compose ps 2>/dev/null || echo "No podman-compose running"
    
    echo "=== Health Check ==="
    if curl -s http://localhost:8080/healthz > /dev/null; then
        print_status "Service is healthy"
    else
        print_error "Service is not responding"
    fi
}

# Main script
main() {
    local command=${1:-dev}
    
    print_status "Go Bridge Deployment Script"
    print_status "Command: $command"
    
    # Check prerequisites
    check_podman
    
    case $command in
        "dev")
            deploy_dev
            ;;
        "prod")
            deploy_prod
            ;;
        "test")
            deploy_test
            ;;
        "cleanup")
            cleanup
            ;;
        "status")
            status
            ;;
        *)
            print_error "Unknown command: $command"
            echo "Usage: $0 [dev|prod|test|cleanup|status]"
            exit 1
            ;;
    esac
}

# Run main function
main "$@" 