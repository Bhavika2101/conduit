#!/bin/bash
set -e

echo "Starting Subscriber..."

# Set environment variables
export LOG_LEVEL=${LOG_LEVEL:-info}
export BUFFER_SIZE=${BUFFER_SIZE:-100}

# Build and run
go build -o bin/subscriber ./cmd/subscriber
./bin/subscriber