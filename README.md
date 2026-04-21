## Features

- GET /health: Health check endpoint for service and Redis status (not rate limited).
- POST /request: Accepts JSON with `user_id` and `payload`, enforces rate limiting per user.
- GET /stats: Returns per-user total request statistics, rate limited per client IP.
- Rate limiting: Sliding window counter middleware, maximum 5 requests per identifier per minute.
- Concurrent request handling using Redis atomic operations.
- Retry logic with backoff for Redis operations (3 retries).
- Payload size validation: Middleware enforces 1KB max for all requests.
- Configuration via .env file (Redis address and port).
- Logging for monitoring and debugging.

## Requirements

- Go 1.25+
- Running Redis server (configurable via .env)

## Installation

1. Clone or download the project.
2. Run `go mod tidy` to install dependencies.
3. Ensure Redis is running.
4. Configure Redis address in .env if needed.

## Running

```bash
go run main.go
```

The server will start on the port specified in .env (default 8080 if not set).

## API Endpoints

All endpoints except /health are rate limited (sliding window, 5 requests per minute per identifier).

### GET /health

Returns the health status of the service and Redis connection.

Returns:
- 200 OK: `{"status": "healthy"}`
- 503 Service Unavailable: `{"status": "unhealthy", "error": "error message"}`

### POST /request

Accepts JSON:
```json
{
  "user_id": "user123",
  "payload": "some data"
}
```

Rate limited per `user_id`.

Returns:
- 200 OK: `{"message": "Request processed", "payload": "some data"}`
- 400 Bad Request: Invalid JSON or payload too large (>1KB).
- 429 Too Many Requests: `{"error": "Rate limit exceeded"}` if over 5 requests in sliding window.
- 500 Internal Server Error: Redis issues.

### GET /stats

Returns a JSON object with user IDs as keys and total request counts as values:
```json
{
  "user123": 10,
  "user456": 5
}
```

Rate limited per client IP.

## Project Structure

- `main.go`: Entry point, loads .env, initializes Redis, sets up router, runs server on port from .env.
- `config/`: Redis configuration and constants (window size, max requests, payload size).
- `controllers/`: Business logic for rate limiting and stats.
- `handlers/`: HTTP handlers.
- `middleware/`: Rate limiting and payload size validation middlewares.
- `models/`: Data structures.
- `router/`: Route setup with middlewares.
- `services/`: Service layer for health checks.
- `utils/`: Utility functions like retry logic.

## Limitations

- Sliding window prevents bursts at boundaries but may allow slightly more than 5 in edge cases.
- Stats are stored in Redis without expiration, so they accumulate indefinitely.
- No authentication or authorization.
- Assumes Redis is always available; retries on failure.
- No queueing implemented.
- Not using a message queue for processing payloads asynchronously.

## Design Decisions and Rationale

### 1. **Sliding Window Rate Limiting with Redis Sorted Sets**
- **Decision**: Used Redis sorted sets (ZSET) with timestamps to implement sliding window rate limiting.
- **Rationale**: 
  - More accurate than fixed window counters (prevents burst at boundaries).
  - Automatic cleanup of old entries using ZREM with score range.
  - O(log N) time complexity for insertions and efficient range queries.
  - Atomic operations ensure consistency under concurrent requests.

### 2. **Separate Middleware Package**
- **Decision**: Extracted rate limiting and payload validation into a dedicated middleware package.
- **Rationale**:
  - Single responsibility principle: middleware handles cross-cutting concerns.
  - Reusable middleware can be applied to multiple routes.
  - Clear separation of concerns from business logic.
  - Easier to add new middlewares (logging, CORS, etc.).

### 3. **Service Layer for Health Checks**
- **Decision**: Created a services package with `CheckHealth()` function.
- **Rationale**:
  - Decouples handler from Redis logic.
  - Health check logic can be unit tested independently.
  - Enables layered architecture (handler → service → config).
  - Facilitates future expansion with more services.

### 4. **Configuration via .env File**
- **Decision**: Used environment variables for Redis address and server port.
- **Rationale**:
  - Different configurations for dev, staging, and production environments.
  - No hardcoded secrets in source code.
  - Easy to deploy in containerized environments (Docker, Kubernetes).

### 5. **Context with Timeouts**
- **Decision**: All Redis operations use `context.WithTimeout()` instead of `context.Background()`.
- **Rationale**:
  - Prevents indefinite hangs if Redis is unresponsive.
  - Graceful failure within 5 seconds instead of waiting indefinitely.
  - Production-grade resilience and resource management.
  - Prevents resource leaks from zombie connections.

### 6. **Retry Logic with Exponential Backoff**
- **Decision**: Implemented retry mechanism (3 retries with increasing backoff).
- **Rationale**:
  - Handles transient network issues or temporary Redis unavailability.
  - Exponential backoff (100ms, 200ms, 300ms) prevents overwhelming the database.
  - Improves reliability without adding unnecessary latency.

### 7. **Constants Centralized in Config**
- **Decision**: Moved WindowSize, MaxRequests, MaxPayload, and timeout to config.
- **Rationale**:
  - Single source of truth for configuration values.
  - Easy to modify limits without changing code in multiple places.
  - Improves maintainability and reduces bugs.

### 8. **Router Package for Route Management**
- **Decision**: Centralized route setup in a dedicated router package.
- **Rationale**:
  - Single location to manage all routes and middlewares.
  - Easy to add new routes without cluttering main.go.
  - Enables consistent middleware application across routes.

### 9. **Per-User Rate Limiting for /request, Per-IP for /stats**
- **Decision**: Different rate limit identifiers based on endpoint.
- **Rationale**:
  - `/request` rate limits per user to prevent abuse by single user.
  - `/stats` rate limits per client IP to prevent scraping statistics.
  - Flexible identification based on endpoint sensitivity.

### 10. **Payload Size Validation at Middleware Level**
- **Decision**: Validate Content-Length in middleware, not in handler.
- **Rationale**:
  - Prevents malformed or oversized requests from reaching handlers.
  - Early rejection at the middleware layer improves efficiency.
  - Consistent validation across all endpoints.

## Future Improvements (If Given More Time)

### 1. **Distributed Rate Limiting with Redis Cluster**
- Implement rate limiting across multiple API servers using Redis cluster.
- Ensures consistent limits regardless of which server handles the request.
- Provides high availability and disaster recovery.

### 2. **Sliding Window with Lua Scripts**
- Replace individual ZSET operations with atomic Lua scripts in Redis.
- Ensures 100% accuracy without race conditions.
- Reduces number of Redis round-trips from 3 to 1.

### 3. **Token Bucket Algorithm Locally**
- Implement token bucket for more sophisticated rate limiting.
- Allows burst capacity while maintaining average rate limit.
- Better for scenarios with variable request patterns.

### 4. **Database Persistence**
- Store request stats in PostgreSQL or MongoDB for long-term analysis.
- Redis for real-time rate limiting, database for historical records.
- Enable reporting and analytics on historical data.

### 5. **API Authentication**
- Implement JWT or API key-based authentication.
- Rate limit per authenticated user instead of user ID from request.
- Prevent spoofing and unauthorized access.

### 6. **Metrics and Monitoring**
- Integrate Prometheus for metrics collection (requests, rate limit hits, latencies).
- Add Grafana dashboards for visualization.
- Set up alerts for anomalies (high rate limit hits, slow responses).

### 7. **Structured Logging**
- Replace standard log package with structured logging (e.g., logrus, zap).
- Output JSON logs for better parsing and analysis by log aggregation tools.
- Include request IDs for distributed tracing.

### 9. **Rate Limit Response Headers**
- Include `RateLimit-Limit`, `RateLimit-Remaining`, `RateLimit-Reset` headers.
- Allow clients to proactively adjust request frequency.
- Standard practice following RFC 6585.

### 10. **Graceful Shutdown**
- Implement signal handling (SIGTERM, SIGINT).
- Close Redis connection gracefully on shutdown.
- Allow in-flight requests to complete before exiting.

### 11. **Custom Rate Limiting Policies**
- Different limits for different user tiers (free, pro, enterprise).
- Time-based limits (different during peak hours).
- Endpoint-specific limits.

### 12. **Redis Failover**
- Implement Redis Sentinel for automatic failover.
- Connection pooling with health checks.
- Fallback to in-memory rate limiting if Redis unavailable (degraded mode).