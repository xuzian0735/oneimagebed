#!/bin/bash
set -e

# Build script for OneDrive Image Hosting
# Usage: ./build.sh [dev|release|docker]

MODE=${1:-dev}
PROJECT_DIR=$(cd "$(dirname "$0")" && pwd)

build_frontend() {
    echo "=== Building frontend ==="
    cd "$PROJECT_DIR/frontend"
    npm ci --silent
    npm run build-only
    cd "$PROJECT_DIR"
    echo "Frontend built to public/dist/"
}

build_backend() {
    echo "=== Building backend ==="
    cd "$PROJECT_DIR"
    go mod tidy
    CGO_ENABLED=0 go build -ldflags="-s -w" -o server ./cmd/server
    echo "Backend built: ./server"
}

case $MODE in
    dev)
        echo "=== Development build ==="
        build_frontend
        build_backend
        echo ""
        echo "Run with: ./server"
        echo "Or: cd frontend && npm run dev (for hot reload frontend)"
        ;;
    release)
        echo "=== Release build ==="
        build_frontend
        build_backend
        echo "Release binary ready: ./server"
        ;;
    docker)
        echo "=== Docker build ==="
        docker build -t onedrive-image-hosting .
        echo "Docker image built: onedrive-image-hosting"
        ;;
    *)
        echo "Usage: $0 [dev|release|docker]"
        exit 1
        ;;
esac
