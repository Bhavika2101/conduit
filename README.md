# conduit
A publisher/subscriber system built in Go using channels.

## Usage Instructions

### Prerequisites
- Go 1.21 or higher
- Make (optional, for using Makefile commands)

### Quick Start

1. **Clone and setup:**
```bash
git clone <your-repo-url>
cd conduit
go mod tidy
```

2. **Run the complete demo:**
```bash
make demo
```

3. **Or run components separately:**

   **Terminal 1 - Start Server:**
   ```bash
   make run-server
   ```

   **Terminal 2 - Start Subscriber:**
   ```bash
   make run-subscriber
   ```

   **Terminal 3 - Start Publisher:**
   ```bash
   make run-publisher
   ```

### HTTP API Usage

When the server is running, you can use the HTTP API:

**Publish a message:**
```bash
curl -X POST http://localhost:8080/publish \
  -H "Content-Type: application/json" \
  -d '{
    "topic": "test-topic",
    "payload": {"message": "Hello, World!"},
    "headers": {"source": "api"}
  }'
```

**Get all topics:**
```bash
curl http://localhost:8080/topics
```

**Get topic stats:**
```bash
curl http://localhost:8080/topics/test-topic/stats
```

### Environment Variables

- `LOG_LEVEL`: Logging level (debug, info, warn, error) - default: info
- `SERVER_PORT`: HTTP server port - default: 8080
- `BUFFER_SIZE`: Channel buffer size - default: 100
- `ENABLE_HTTP`: Enable HTTP API - default: true

### Docker Usage

Build and run with Docker:
```bash
# Build Docker image
make docker-build

# Run server in Docker
docker run -p 8080:8080 pubsub-app

# Run with environment variables
docker run -p 8080:8080 \
  -e LOG_LEVEL=debug \
  -e BUFFER_SIZE=200 \
  pubsub-app
```

### Development Commands

```bash
# Install dependencies
make deps

# Format code
make fmt

# Run linter
make lint

# Run tests
make test

# Run all quality checks
make check

# Setup development environment
make dev-setup

# Clean build artifacts
make clean
```

### Architecture & SOLID Principles

This application follows SOLID principles:

1. **Single Responsibility Principle (SRP)**:
   - Each package has a single responsibility
   - `broker` handles message routing
   - `publisher` handles message publishing
   - `subscriber` handles message consumption
   - `message` handles message structure

2. **Open/Closed Principle (OCP)**:
   - Interfaces allow for easy extension
   - New broker implementations can be added without changing existing code
   - New message handlers can be implemented without modifying the subscriber

3. **Liskov Substitution Principle (LSP)**:
   - All implementations can be substituted for their interfaces
   - `InMemoryBroker` can be replaced with any `MessageBroker` implementation

4. **Interface Segregation Principle (ISP)**:
   - Interfaces are focused and minimal
   - `MessageHandler`, `Publisher`, and `Subscriber` interfaces are specific to their roles

5. **Dependency Inversion Principle (DIP)**:
   - High-level modules depend on abstractions (interfaces)
   - Concrete implementations are injected as dependencies

### Key Features

- **Thread-safe**: Uses proper synchronization with mutexes
- **Graceful shutdown**: Handles SIGINT/SIGTERM signals
- **Configurable**: Environment-based configuration
- **Observable**: Structured logging with different levels
- **Scalable**: Buffered channels prevent blocking
- **HTTP API**: RESTful endpoints for external integration
- **Docker support**: Containerized deployment ready
- **Production-ready**: Error handling, logging, and monitoring

### Testing

Run tests with coverage:
```bash
# Run all tests
go test -v ./...

# Run tests with coverage
go test -v -cover ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Project Structure Explained

- **`cmd/`**: Application entry points
- **`internal/`**: Private application code
- **`pkg/`**: Public library code that can be imported
- **`api/`**: API layer (HTTP handlers)
- **`scripts/`**: Utility scripts for running the application
- **`docker/`**: Docker-related files

### Message Flow

1. **Publisher** creates a message with topic, payload, and headers
2. **Broker** receives the message and routes it to all subscribers of that topic
3. **Subscribers** receive messages through Go channels
4. **Message Handlers** process the received messages

### Monitoring and Health Checks

The HTTP API provides endpoints for monitoring:
- `/topics` - List all active topics
- `/topics/{topic}/stats` - Get subscriber count for a topic

### Extending the System

To add new features:

1. **New Broker Implementation**:
   ```go
   type RedisBroker struct {
       // Redis client implementation
   }
   
   func (r *RedisBroker) Subscribe(topic string, bufferSize int) (<-chan *message.Message, error) {
       // Implement Redis-based subscription
   }
   ```

2. **New Message Handler**:
   ```go
   type EmailHandler struct {
       emailService EmailService
   }
   
   func (e *EmailHandler) Handle(msg *message.Message) error {
       // Process email notifications
   }
   ```

3. **New Transport Layer**:
   - Add gRPC support
   - Add WebSocket support
   - Add message persistence

### Performance Considerations

- **Channel Buffer Size**: Adjust `BUFFER_SIZE` based on message throughput
- **Goroutine Pool**: For high-throughput scenarios, consider implementing a worker pool
- **Message Persistence**: Current implementation is in-memory only
- **Load Balancing**: Multiple subscriber instances can be load-balanced

This implementation provides a solid foundation for a production-grade pub/sub system that can be extended and customized based on specific requirements.
