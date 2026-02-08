# Chaos Engineering Mini Tool for Go

A lightweight, educational chaos engineering tool for testing the resilience of HTTP services.

## What is Chaos Engineering?

**Chaos Engineering** is the discipline of experimenting on a system to build confidence in the system's capability to withstand turbulent conditions in production.

In simple terms: **Break things on purpose to find weaknesses before they cause real problems.**

### Why Chaos Engineering?

Modern distributed systems are complex. They depend on:
- External APIs that can be slow or unavailable
- Databases that can timeout
- Network connections that can fail
- Services that can become overloaded

**Traditional testing** validates that systems work when everything is perfect.
**Chaos engineering** validates that systems *degrade gracefully* when things go wrong.

### Key Benefits

- **Find bugs before production** - Discover timeout issues, missing retry logic, poor error handling
- **Build resilience** - Force your system to handle failures gracefully
- **Test monitoring** - Verify that your alerts fire when services degrade
- **Improve confidence** - Know your system can survive real-world failures

## What This Tool Does

This mini tool injects **controlled failures** into HTTP services:

1. **Random Latency** - Simulates slow networks, overloaded databases, or sluggish APIs
2. **Random HTTP 500 Errors** - Simulates service failures, crashes, or outages

You can:
- Enable/disable chaos **without restarting** the server
- Adjust failure rates and latency ranges **at runtime**
- Test how your clients handle timeouts, retries, and errors

## Getting Started

### Prerequisites

- Go 1.21+ installed
- Basic understanding of HTTP and REST APIs

### Installation

```bash
# Clone or navigate to the project directory
cd chaos-go

# Download dependencies (if any)
go mod download

# Run the server
go run main.go
```

### CLI Flags

```bash
--port int              # HTTP server port (default: 8080)
--chaos-enabled bool    # Enable chaos at startup (default: false)
```

### Example Usage

```bash
# Start server on port 8080 with chaos disabled
go run main.go

# Start server on port 3000 with chaos enabled
go run main.go --port 3000 --chaos-enabled

# Build and run the binary
go build -o chaos-server
./chaos-server --port 8080
```

## Testing the Tool

### 1. Start the Server

```bash
go run main.go
```

You should see:
```
Chaos Engineering Server starting on port 8080
   Chaos injection: false

Available endpoints:
   Application:
     GET  http://localhost:8080/hello

   Chaos Admin API:
     POST http://localhost:8080/chaos/enable
     POST http://localhost:8080/chaos/disable
     POST http://localhost:8080/chaos/config
     GET  http://localhost:8080/chaos/status
```

### 2. Test the Normal Endpoint (No Chaos)

```bash
curl http://localhost:8080/hello?name=Alice
```

Response:
```json
{"message": "Hello, Alice!", "timestamp": "2026-02-08T10:30:00Z"}
```

This should respond instantly without errors.

### 3. Check Chaos Status

```bash
curl http://localhost:8080/chaos/status
```

Response:
```json
{
  "enabled": false,
  "latency_min_ms": 100,
  "latency_max_ms": 1000,
  "error_rate": 0
}
```

### 4. Enable Chaos Injection

```bash
curl -X POST http://localhost:8080/chaos/enable
```

Response:
```json
{
  "status": "enabled",
  "message": "Chaos injection is now active"
}
```

### 5. Configure Chaos Parameters

```bash
# Set latency to 500-2000ms and 30% error rate
curl -X POST http://localhost:8080/chaos/config \
  -H "Content-Type: application/json" \
  -d '{
    "latency_min_ms": 500,
    "latency_max_ms": 2000,
    "error_rate": 0.3
  }'
```

Response:
```json
{
  "status": "updated",
  "message": "Chaos configuration updated successfully",
  "latency_min_ms": 500,
  "latency_max_ms": 2000,
  "error_rate": 0.3
}
```

### 6. Test with Chaos Active

Now test the `/hello` endpoint multiple times:

```bash
# Run this several times to see different chaos effects
curl http://localhost:8080/hello?name=Chaos

# Or use a loop to test multiple requests
for i in {1..10}; do
  echo "Request $i:"
  time curl http://localhost:8080/hello
  echo -e "\n"
done
```

**You should observe:**
- Some requests are **delayed** (500-2000ms based on config)
- About **30% of requests fail** with HTTP 500 errors
- About **70% succeed** normally (but may still have latency)

### 7. Disable Chaos

```bash
curl -X POST http://localhost:8080/chaos/disable
```

Now requests should return to normal behavior.

## Real-World Testing Scenarios

### Scenario 1: Test Client Timeouts

**Goal:** Verify your client properly handles slow services

```bash
# Enable chaos with high latency
curl -X POST http://localhost:8080/chaos/enable
curl -X POST http://localhost:8080/chaos/config \
  -d '{"latency_min_ms": 3000, "latency_max_ms": 5000, "error_rate": 0}'

# Make requests with a client that has a 2-second timeout
# Expected: Client should timeout and handle it gracefully
```

### Scenario 2: Test Retry Logic

**Goal:** Verify your client retries failed requests

```bash
# Enable chaos with high error rate but no latency
curl -X POST http://localhost:8080/chaos/config \
  -d '{"latency_min_ms": 0, "latency_max_ms": 0, "error_rate": 0.8}'

# Make requests with retry logic
# Expected: Most requests eventually succeed after retries
```

### Scenario 3: Test Graceful Degradation

**Goal:** Verify your system continues working despite partial failures

```bash
# Enable moderate chaos (30% errors, some latency)
curl -X POST http://localhost:8080/chaos/config \
  -d '{"latency_min_ms": 200, "latency_max_ms": 1000, "error_rate": 0.3}'

# Expected: System should handle failures gracefully:
# - Show cached data if available
# - Display user-friendly error messages
# - Continue serving other features
```

## Architecture & Design

### Thread-Safe Configuration

The `chaos.Config` struct uses `sync.RWMutex` to ensure safe concurrent access from multiple HTTP request goroutines. This allows:
- Reading config during request handling (read lock)
- Updating config via admin API (write lock)
- No race conditions or corrupted state

### Middleware Pattern

The chaos middleware wraps existing HTTP handlers:
```go
handler := chaosMiddleware.Handler(yourMux)
```

This allows:
- **Non-invasive testing** - No changes to application code
- **Easy enable/disable** - Toggle chaos without code changes
- **Realistic testing** - Affects the entire request path

### Graceful Shutdown

The server uses `context.WithTimeout` for graceful shutdown:
- Waits for in-flight requests to complete (up to 10 seconds)
- Prevents dropping active connections
- Ensures clean resource cleanup

## Educational Notes

### Why This Tool is Simple

This is an **educational** implementation focused on:
- **Clarity** - Easy to understand and modify
- **Simplicity** - Standard library only, no external dependencies
- **Practicality** - Immediately useful for testing

## Further Reading

- [Principles of Chaos Engineering](https://principlesofchaos.org/)
- [Netflix Chaos Engineering](https://netflixtechblog.com/tagged/chaos-engineering)
- [The Chaos Engineering Book](https://www.oreilly.com/library/view/chaos-engineering/9781491988459/)

## License

This is an educational tool. Use freely for learning and testing.

## Contributing

This is a minimal educational tool. Feel free to:
- Use it as a starting point for your own chaos tools
- Extend it for your specific testing needs
- Share improvements and learnings

---