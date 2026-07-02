# Talos Operational Runbook

> Production deployment, monitoring, and incident response guide for Talos AI Agent Framework.

## Quick Reference

| Command | Description |
|---------|-------------|
| `task build` | Build all Go applications |
| `task test` | Run all tests |
| `task lint` | Run linters |
| `task vet` | Run go vet |
| `task format` | Format code |
| `task deps` | Sync Go workspace |

## Prerequisites

- Go 1.26+
- PostgreSQL (optional, for persistent storage)
- Task runner (`task` or `go-task`)

## Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `TALOS_PORT` | No | `8081` | HTTP listen port |
| `TALOS_MODEL` | No | `openai/gpt-4o` | Default LLM model |
| `TALOS_DEFAULT_PROVIDER` | No | `openrouter` | Default provider name |
| `TALOS_DATABASE_URL` | No | — | PostgreSQL connection string |
| `TALOS_JWT_SECRET` | Yes* | — | JWT signing key (*required for auth) |
| `TALOS_DEBUG` | No | `false` | Enable debug logging |
| `OPENROUTER_API_KEY` | Yes** | — | OpenRouter API key |
| `GEMINI_API_KEY` | Yes** | — | Google Gemini API key |

**At least one LLM provider API key is required.*

## Development Setup

### 1. Install Dependencies

```bash
# Install Go dependencies
go mod download

# Install task runner (if not installed)
go install github.com/go-task/task/v3/cmd/task@latest
```

### 2. Configure Environment

```bash
# Copy example env file
cp .env.example .env

# Edit .env with your configuration
# Required: At least one LLM provider API key
```

### 3. Verify Setup

```bash
# Build all applications
task build

# Run tests
task test

# Run linter
task lint
```

## Production Deployment

### Docker Deployment

```bash
# Build Docker image
docker build -t talos-agentd .

# Run with environment variables
docker run -d \
  --name talos \
  -p 8081:8081 \
  -e TALOS_JWT_SECRET=your-secret \
  -e OPENROUTER_API_KEY=your-key \
  -e TALOS_DATABASE_URL=postgres://user:pass@localhost:5432/talos \
  talos-agentd
```

### Docker Compose

```yaml
version: '3.8'
services:
  talos:
    build: .
    ports:
      - "8081:8081"
    environment:
      - TALOS_JWT_SECRET=${TALOS_JWT_SECRET}
      - OPENROUTER_API_KEY=${OPENROUTER_API_KEY}
      - TALOS_DATABASE_URL=postgres://talos:talos@postgres:5432/talos
    depends_on:
      - postgres
  
  postgres:
    image: postgres:16-alpine
    environment:
      - POSTGRES_DB=talos
      - POSTGRES_USER=talos
      - POSTGRES_PASSWORD=talos
    volumes:
      - postgres_data:/var/lib/postgresql/data

volumes:
  postgres_data:
```

### Kubernetes Deployment

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: talos-agentd
spec:
  replicas: 2
  selector:
    matchLabels:
      app: talos-agentd
  template:
    metadata:
      labels:
        app: talos-agentd
    spec:
      containers:
      - name: talos
        image: talos-agentd:latest
        ports:
        - containerPort: 8081
        env:
        - name: TALOS_JWT_SECRET
          valueFrom:
            secretKeyRef:
              name: talos-secrets
              key: jwt-secret
        - name: OPENROUTER_API_KEY
          valueFrom:
            secretKeyRef:
              name: talos-secrets
              key: openrouter-key
        - name: TALOS_DATABASE_URL
          valueFrom:
            secretKeyRef:
              name: talos-secrets
              key: database-url
        livenessProbe:
          httpGet:
            path: /health
            port: 8081
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /health
            port: 8081
          initialDelaySeconds: 5
          periodSeconds: 5
```

## Health Checks

### Basic Health Check

```bash
curl http://localhost:8081/health
```

Response:
```json
{
  "status": "ok"
}
```

### Deep Health Check

```bash
curl http://localhost:8081/health?deep=true
```

Response (with database):
```json
{
  "status": "ok",
  "database": "connected"
}
```

## Monitoring

### Key Metrics to Monitor

1. **Response Time**: Monitor `/api/v1/agent/chat` endpoint latency
2. **Error Rate**: Track 5xx errors on all endpoints
3. **Memory Usage**: Monitor Go runtime memory allocation
4. **Goroutine Count**: Watch for goroutine leaks
5. **Database Connections**: Monitor connection pool usage

### Logging

Talos uses structured logging with `slog`:

- **JSON format** in production (default)
- **Text format** in debug mode (`TALOS_DEBUG=true`)

Log levels:
- `INFO`: Normal operations
- `WARN`: Non-critical issues
- `ERROR`: Critical failures
- `DEBUG`: Detailed debugging (debug mode only)

### OpenTelemetry Tracing

Configure tracing with environment variables:

```bash
OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4317
OTEL_SERVICE_NAME=talos-agentd
OTEL_RESOURCE_ATTRIBUTES=deployment.environment=production
```

## Incident Response

### Common Issues

#### 1. Server Won't Start

**Symptoms**: Application exits immediately after start

**Checks**:
```bash
# Check if port is in use
lsof -i :8081

# Check environment variables
env | grep TALOS

# Check database connection (if using PostgreSQL)
psql $TALOS_DATABASE_URL -c "SELECT 1"
```

**Solutions**:
- Change port: `TALOS_PORT=8082`
- Verify API keys are set correctly
- Ensure database is accessible

#### 2. High Memory Usage

**Symptoms**: Application memory grows continuously

**Checks**:
```bash
# Check goroutine count
curl http://localhost:8081/health | jq '.goroutines'

# Check memory allocation
go tool pprof http://localhost:8081/debug/pprof/heap
```

**Solutions**:
- Restart application to clear memory
- Check for goroutine leaks
- Review session cleanup worker configuration

#### 3. Database Connection Errors

**Symptoms**: `connection refused` or `too many connections`

**Checks**:
```bash
# Check database status
pg_isready -h localhost -p 5432

# Check connection count
psql $TALOS_DATABASE_URL -c "SELECT count(*) FROM pg_stat_activity"
```

**Solutions**:
- Increase `MaxOpenConns` in database configuration
- Verify database credentials
- Check database server status

#### 4. LLM Provider Errors

**Symptoms**: `401 Unauthorized` or `429 Too Many Requests`

**Checks**:
```bash
# Verify API key
curl -H "Authorization: Bearer $OPENROUTER_API_KEY" \
  https://openrouter.ai/api/v1/models | head -20

# Check rate limits
curl -I -H "Authorization: Bearer $OPENROUTER_API_KEY" \
  https://openrouter.ai/api/v1/chat/completions
```

**Solutions**:
- Verify API key is valid and not expired
- Implement rate limiting in application
- Use multiple providers for redundancy

### Rollback Procedure

1. **Stop current deployment**:
   ```bash
   # Docker
   docker stop talos
   
   # Kubernetes
   kubectl rollout undo deployment/talos-agentd
   ```

2. **Deploy previous version**:
   ```bash
   # Docker
   docker run -d --name talos talos-agentd:previous-tag
   
   # Kubernetes
   kubectl set image deployment/talos-agentd talos=talos-agentd:previous-tag
   ```

3. **Verify rollback**:
   ```bash
   curl http://localhost:8081/health
   ```

## Backup and Recovery

### Database Backup

```bash
# Create backup
pg_dump $TALOS_DATABASE_URL > talos_backup_$(date +%Y%m%d_%H%M%S).sql

# Restore backup
psql $TALOS_DATABASE_URL < talos_backup_20240101_120000.sql
```

### Session Data

Sessions are stored in memory by default. For persistent sessions:
1. Configure PostgreSQL database
2. Sessions are automatically persisted
3. Backup database regularly

## Security Considerations

1. **JWT Secret**: Use a strong, randomly generated secret
2. **API Keys**: Store in environment variables, never in code
3. **Database**: Use strong passwords and SSL connections
4. **Network**: Restrict access to known IP addresses
5. **Updates**: Regularly update dependencies for security patches

## Performance Tuning

### Database Connection Pool

```go
db.SetMaxOpenConns(25)    // Maximum open connections
db.SetMaxIdleConns(5)     // Minimum idle connections
db.SetConnMaxLifetime(5 * time.Minute)  // Connection max lifetime
db.SetConnMaxIdleTime(3 * time.Minute)  // Idle connection timeout
```

### Rate Limiting

```go
// Configure rate limiter
limiter := ratelimit.New(100)  // 100 requests per minute
```

### Session Cleanup

```go
// Configure session cleanup worker
sessionCleanupWorker := worker.NewBackgroundWorker(
    "session-cleanup",
    1*time.Hour,  // Run every hour
    func(ctx context.Context) {
        removed, err := sessionStore.CleanupExpired(ctx, maxSessionAge)
    },
)
```

## Development Workflow

### Adding New Features

1. Create feature branch: `git checkout -b feature/feature-name`
2. Implement changes with tests
3. Run `task test` and `task lint`
4. Create pull request
5. Merge after review

### Running Tests

```bash
# Run all tests
task test

# Run specific package tests
go test ./engine/core/agent/...

# Run VCR tests (replay mode)
task test:vcr

# Record new VCR cassettes (requires API keys)
task test:vcr:record

# Run integration tests
go test -tags=integration ./...
```

### Code Quality

```bash
# Run linter
task lint

# Format code
task format

# Run go vet
task vet

# Check for security vulnerabilities
task security:audit
```

## Support

- **Documentation**: See `docs/` directory
- **Examples**: See `examples/` directory
- **Issues**: Report at GitHub repository
- **Contributing**: See `CONTRIBUTING.md`
