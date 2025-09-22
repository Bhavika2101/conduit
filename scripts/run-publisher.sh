#!/bin/bash
set -e

echo "Starting Publisher..."

# Set environment variables
export LOG_LEVEL=${LOG_LEVEL:-info}

# Build and run
go build -o bin/publisher ./cmd/publisher
./bin/publisher