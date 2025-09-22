# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build binaries
RUN go build -o bin/server ./cmd/server
RUN go build -o bin/publisher ./cmd/publisher
RUN go build -o bin/subscriber ./cmd/subscriber

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy binaries from builder stage
COPY --from=builder /app/bin/ ./

# Expose port
EXPOSE 8080

# Default command
CMD ["./server"]