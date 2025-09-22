#!/bin/bash
set -e

echo "Starting PubSub Server..."

# Set environment variables
export LOG_LEVEL=${LOG_LEVEL:-info}
export SERVER_PORT=${SERVER_PORT:-8080}
export BUFFER_SIZE=${BUFFER_SIZE:-100}
export ENABLE_HTTP=${ENABLE_HTTP:-true}

# Build and run
go build -o bin/server ./cmd/server
./bin/server