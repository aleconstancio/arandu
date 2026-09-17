# Arandu Deployment Guide

> Comprehensive guide for deploying Arandu AI Agent Framework to production.

## Table of Contents

- [Prerequisites](#prerequisites)
- [Deployment Options](#deployment-options)
- [Docker Deployment](#docker-deployment)
- [Kubernetes Deployment](#kubernetes-deployment)
- [ Bare Metal Deployment](#bare-metal-deployment)
- [Configuration](#configuration)
- [Database Setup](#database-setup)
- [Monitoring](#monitoring)
- [Scaling](#scaling)
- [Troubleshooting](#troubleshooting)

## Prerequisites

### System Requirements

| Resource | Minimum | Recommended |
|----------|---------|-------------|
| CPU | 2 cores | 4+ cores |
| RAM | 2 GB | 4+ GB |
| Disk | 10 GB | 20+ GB |
| Network | 100 Mbps | 1 Gbps |

### Software Requirements

- Go 1.26+ (for building from source)
- Docker 24+ (for container deployment)
- PostgreSQL 15+ (optional, for persistent storage)
- GCC (required for CGO - PostgreSQL driver)

### External Services

- **LLM Provider API Key**: At least one of:
  - OpenRouter API key
  - Gemini API key
- **PostgreSQL Database** (optional): For persistent sessions and memory

## Deployment Options

| Option | Complexity | Scalability | Best For |
|--------|------------|-------------|----------|
| Docker | Low | Medium | Development, small production |
| Kubernetes | High | High | Large production, auto-scaling |
| Bare Metal | Medium | Low | On-premise, specific requirements |

## Docker Deployment

### Important Note

The project currently uses a local `replace` directive for the `arandu/infra` in `go.mod`. This means Docker builds require the `arandu/infra` to be available. For production deployments, you should:

1. **Publish the `arandu/infra`** to a Go module proxy (recommended)
2. **Remove the `replace` directive** and use the published version
3. **Use a multi-stage build** that includes the `arandu/infra` source

### Quick Start

```bash
# Build the image (requires arandu/infra module to be available)
docker build -t agentd -f apps/agentd/Dockerfile .

# Run with minimal configuration
docker run -d \
  --name arandu \
  -p 8081:8081 \
  -e ARANDU_JWT_SECRET=your-secret-key \
  -e OPENROUTER_API_KEY=your-api-key \
  agentd
```

### Production Configuration

```bash
docker run -d \
  --name arandu \
  -p 8081:8081 \
  --restart unless-stopped \
  --memory 2g \
  --cpus 2 \
  -e ARANDU_JWT_SECRET=${ARANDU_JWT_SECRET} \
  -e OPENROUTER_API_KEY=${OPENROUTER_API_KEY} \
  -e ARANDU_DATABASE_URL=postgres://arandu:password@postgres:5432/arandu \
  -e ARANDU_DEBUG=false \
  -e OTEL_EXPORTER_OTLP_ENDPOINT=http://jaeger:4317 \
  -e OTEL_SERVICE_NAME=agentd \
  agentd
```

### Docker Compose

```yaml
version: '3.8'

services:
  arandu:
    build:
      context: .
      dockerfile: apps/agentd/Dockerfile
    ports:
      - "8081:8081"
    environment:
      - ARANDU_JWT_SECRET=${ARANDU_JWT_SECRET}
      - OPENROUTER_API_KEY=${OPENROUTER_API_KEY}
      - ARANDU_DATABASE_URL=postgres://arandu:${POSTGRES_PASSWORD}@postgres:5432/arandu
      - ARANDU_DEBUG=false
    depends_on:
      postgres:
        condition: service_healthy
    restart: unless-stopped
    deploy:
      resources:
        limits:
          memory: 2G
          cpus: '2.0'
    healthcheck:
      test: ["CMD", "wget", "--spider", "-q", "http://localhost:8081/health"]
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 40s

  postgres:
    image: postgres:16-alpine
    environment:
      - POSTGRES_DB=arandu
      - POSTGRES_USER=arandu
      - POSTGRES_PASSWORD=${POSTGRES_PASSWORD}
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U arandu"]
      interval: 10s
      timeout: 5s
      retries: 5
    restart: unless-stopped

  # Optional: Jaeger for tracing
  jaeger:
    image: jaegertracing/all-in-one:latest
    ports:
      - "16686:16686"  # UI
      - "4317:4317"    # OTLP gRPC
      - "4318:4318"    # OTLP HTTP
    environment:
      - COLLECTOR_OTLP_ENABLED=true

volumes:
  postgres_data:
```

### Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `ARANDU_JWT_SECRET` | Yes | — | JWT signing key (min 32 chars) |
| `OPENROUTER_API_KEY` | Yes* | — | OpenRouter API key |
| `GEMINI_API_KEY` | Yes* | — | Gemini API key |
| `ARANDU_DATABASE_URL` | No | — | PostgreSQL connection string |
| `ARANDU_PORT` | No | `8081` | HTTP listen port |
| `ARANDU_MODEL` | No | `openai/gpt-4o` | Default LLM model |
| `ARANDU_DEFAULT_PROVIDER` | No | `openrouter` | Default provider |
| `ARANDU_DEBUG` | No | `false` | Enable debug logging |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | No | — | Jaeger/OTLP endpoint |
| `OTEL_SERVICE_NAME` | No | `agentd` | Service name for tracing |

*At least one LLM provider API key is required.

## Kubernetes Deployment

### Namespace

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: arandu
  labels:
    app.kubernetes.io/name: arandu
```

### Secrets

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: arandu-secrets
  namespace: arandu
type: Opaque
stringData:
  jwt-secret: "your-jwt-secret-here"
  openrouter-key: "your-openrouter-api-key"
  database-url: "postgres://arandu:password@postgres:5432/arandu"
```

### ConfigMap

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: arandu-config
  namespace: arandu
data:
  ARANDU_PORT: "8081"
  ARANDU_MODEL: "openai/gpt-4o"
  ARANDU_DEFAULT_PROVIDER: "openrouter"
  ARANDU_DEBUG: "false"
  OTEL_SERVICE_NAME: "agentd"
```

### Deployment

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: agentd
  namespace: arandu
  labels:
    app: agentd
spec:
  replicas: 2
  selector:
    matchLabels:
      app: agentd
  template:
    metadata:
      labels:
        app: agentd
    spec:
      containers:
      - name: arandu
        image: agentd:latest
        ports:
        - containerPort: 8081
          name: http
          protocol: TCP
        envFrom:
        - configMapRef:
            name: arandu-config
        env:
        - name: ARANDU_JWT_SECRET
          valueFrom:
            secretKeyRef:
              name: arandu-secrets
              key: jwt-secret
        - name: OPENROUTER_API_KEY
          valueFrom:
            secretKeyRef:
              name: arandu-secrets
              key: openrouter-key
        - name: ARANDU_DATABASE_URL
          valueFrom:
            secretKeyRef:
              name: arandu-secrets
              key: database-url
        resources:
          requests:
            memory: "512Mi"
            cpu: "500m"
          limits:
            memory: "2Gi"
            cpu: "2000m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8081
          initialDelaySeconds: 30
          periodSeconds: 10
          timeoutSeconds: 5
          failureThreshold: 3
        readinessProbe:
          httpGet:
            path: /health
            port: 8081
          initialDelaySeconds: 5
          periodSeconds: 5
          timeoutSeconds: 3
          failureThreshold: 3
        startupProbe:
          httpGet:
            path: /health
            port: 8081
          failureThreshold: 30
          periodSeconds: 10
      terminationGracePeriodSeconds: 30
```

### Service

```yaml
apiVersion: v1
kind: Service
metadata:
  name: agentd
  namespace: arandu
spec:
  selector:
    app: agentd
  ports:
  - port: 8081
    targetPort: 8081
    protocol: TCP
    name: http
  type: ClusterIP
```

### Ingress

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: agentd
  namespace: arandu
  annotations:
    nginx.ingress.kubernetes.io/proxy-body-size: "10m"
    nginx.ingress.kubernetes.io/proxy-read-timeout: "300"
    nginx.ingress.kubernetes.io/proxy-send-timeout: "300"
    # For SSE streaming
    nginx.ingress.kubernetes.io/proxy-buffering: "off"
spec:
  ingressClassName: nginx
  rules:
  - host: arandu.yourdomain.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: agentd
            port:
              number: 8081
  tls:
  - hosts:
    - arandu.yourdomain.com
    secretName: arandu-tls
```

### Horizontal Pod Autoscaler

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: agentd
  namespace: arandu
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: agentd
  minReplicas: 2
  maxReplicas: 10
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80
```

## Bare Metal Deployment

### Build from Source

```bash
# Clone the repository
git clone https://github.com/urupedev/arandu.git
cd arandu

# Build the application
task build

# Or build specifically
go build -o /usr/local/bin/agentd ./apps/agentd
```

### Systemd Service

```ini
[Unit]
Description=Arandu AI Agent Daemon
After=network.target postgresql.service
Wants=postgresql.service

[Service]
Type=simple
User=arandu
Group=arandu
WorkingDirectory=/opt/arandu
ExecStart=/usr/local/bin/agentd
Restart=always
RestartSec=10
TimeoutStopSec=30

# Environment
EnvironmentFile=/etc/arandu/environment

# Security
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
ReadOnlyPaths=/opt/arandu
ReadWritePaths=/var/lib/arandu

# Resources
LimitNOFILE=65536
MemoryMax=2G
CPUQuota=200%

[Install]
WantedBy=multi-user.target
```

### Environment File

```bash
# /etc/arandu/environment
ARANDU_JWT_SECRET=your-secret-key
OPENROUTER_API_KEY=your-api-key
ARANDU_DATABASE_URL=postgres://arandu:password@localhost:5432/arandu
ARANDU_PORT=8081
ARANDU_DEBUG=false
```

### Create User and Directories

```bash
# Create user
sudo useradd -r -s /bin/false arandu

# Create directories
sudo mkdir -p /opt/arandu /var/lib/arandu
sudo chown -R arandu:arandu /opt/arandu /var/lib/arandu

# Copy binary
sudo cp agentd /usr/local/bin/
sudo chown arandu:arandu /usr/local/bin/agentd

# Enable and start
sudo systemctl daemon-reload
sudo systemctl enable agentd
sudo systemctl start agentd
```

## Configuration

### Configuration File

Create a YAML configuration file:

```yaml
# /etc/arandu/config.yaml
port: 8081
default_model: openai/gpt-4o
default_provider: openrouter
database_url: postgres://arandu:password@localhost:5432/arandu
jwt_secret: your-secret-key
debug: false

providers:
  openrouter:
    type: openai-compat
    base_url: https://openrouter.ai/api/v1
    api_key: ${OPENROUTER_API_KEY}

mcp:
  filesystem:
    type: stdio
    command: npx
    args: ["-y", "@modelcontextprotocol/server-filesystem", "/tmp"]
```

### Use Configuration File

```bash
# Set config path
export ARANDU_AGENT_CONFIG=/etc/arandu/config.yaml

# Run application
agentd
```

## Database Setup

### PostgreSQL

```sql
-- Create database and user
CREATE USER arandu WITH PASSWORD 'your-password';
CREATE DATABASE arandu OWNER arandu;

-- Grant privileges
GRANT ALL PRIVILEGES ON DATABASE arandu TO arandu;

-- Connect to database
\c arandu

-- Enable extensions (if needed)
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
```

### Schema Initialization

The application automatically creates required tables on startup:

- `sessions` - Conversation sessions
- `memory_units` - Memory storage
- `billing_events` - Cost tracking

## Monitoring

### Health Checks

```bash
# Basic health check
curl http://localhost:8081/health

# Deep health check (includes database)
curl http://localhost:8081/health?deep=true
```

### Metrics Collection

Configure OpenTelemetry export:

```bash
# Set OTLP endpoint
export OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4317
export OTEL_SERVICE_NAME=agentd

# Start application
agentd
```

### Key Metrics

| Metric | Description | Alert Threshold |
|--------|-------------|-----------------|
| `http_request_duration_seconds` | Request latency | > 5s |
| `http_requests_total` | Request count | Anomaly detection |
| `go_goroutines` | Goroutine count | > 1000 |
| `go_memstats_alloc_bytes` | Memory allocation | > 1.5GB |
| `arandu_llm_calls_total` | LLM API calls | Anomaly detection |
| `arandu_llm_tokens_total` | Token usage | Cost threshold |

### Logging

Configure log level:

```bash
# Production (JSON format)
export ARANDU_DEBUG=false

# Development (text format)
export ARANDU_DEBUG=true
```

## Scaling

### Horizontal Scaling

1. **Load Balancer**: Place multiple instances behind a load balancer
2. **Session Affinity**: Not required (sessions stored in database)
3. **Stateless**: Application is stateless when using PostgreSQL

### Vertical Scaling

Adjust resources based on load:

```yaml
# Kubernetes
resources:
  requests:
    memory: "1Gi"
    cpu: "1000m"
  limits:
    memory: "4Gi"
    cpu: "4000m"
```

### Database Scaling

1. **Connection Pooling**: Use PgBouncer for connection pooling
2. **Read Replicas**: Add read replicas for query distribution
3. **Partitioning**: Partition `billing_events` by date

## Troubleshooting

### Common Issues

#### Application Won't Start

```bash
# Check logs
journalctl -u agentd -f

# Verify configuration
agentd --validate

# Check environment variables
env | grep ARANDU
```

#### Database Connection Failed

```bash
# Test connection
psql $ARANDU_DATABASE_URL -c "SELECT 1"

# Check PostgreSQL status
sudo systemctl status postgresql

# Check connection pool
psql -c "SELECT count(*) FROM pg_stat_activity"
```

#### High Memory Usage

```bash
# Check memory
curl http://localhost:8081/health | jq '.goroutines'

# Profile memory
go tool pprof http://localhost:8081/debug/pprof/heap
```

#### LLM API Errors

```bash
# Verify API key
curl -H "Authorization: Bearer $OPENROUTER_API_KEY" \
  https://openrouter.ai/api/v1/models | head -20

# Check rate limits
curl -I -H "Authorization: Bearer $OPENROUTER_API_KEY" \
  https://openrouter.ai/api/v1/chat/completions
```

### Log Analysis

```bash
# Search for errors
journalctl -u agentd | grep -i error

# Search for slow requests
journalctl -u agentd | grep "duration" | grep -v "duration=0s"

# Search for LLM calls
journalctl -u agentd | grep "LLM call"
```

### Performance Tuning

1. **Increase timeouts** for long-running LLM calls
2. **Adjust connection pool** based on database load
3. **Enable caching** for frequently accessed data
4. **Optimize prompts** to reduce token usage

## Security Hardening

### Checklist

- [ ] Use strong JWT secret (min 32 characters)
- [ ] Enable HTTPS in production
- [ ] Restrict CORS origins
- [ ] Use environment variables for secrets
- [ ] Enable rate limiting
- [ ] Regular security audits (`task security:audit`)
- [ ] Keep dependencies updated
- [ ] Monitor for vulnerabilities

### Network Security

```bash
# Firewall rules (UFW)
sudo ufw allow 8081/tcp
sudo ufw deny 8081/udp

# iptables
iptables -A INPUT -p tcp --dport 8081 -j ACCEPT
iptables -A INPUT -p tcp --dport 8081 -j DROP
```

### Secrets Management

Use a secrets manager (HashiCorp Vault, AWS Secrets Manager, etc.):

```bash
# Example with Vault
export ARANDU_JWT_SECRET=$(vault kv get -field=jwt-secret secret/arandu)
export OPENROUTER_API_KEY=$(vault kv get -field=openrouter-key secret/arandu)
```

## Backup and Recovery

### Database Backup

```bash
# Create backup
pg_dump $ARANDU_DATABASE_URL > backup_$(date +%Y%m%d_%H%M%S).sql

# Restore backup
psql $ARANDU_DATABASE_URL < backup_20240101_120000.sql

# Automated backup (cron)
0 2 * * * /usr/local/bin/backup-arandu.sh
```

### Application Backup

```bash
# Backup configuration
tar -czf arandu-config-$(date +%Y%m%d).tar.gz /etc/arandu/

# Backup sessions (if using in-memory)
# Note: In-memory sessions are not persisted across restarts
```

## Support

- **Documentation**: See `docs/` directory
- **Examples**: See `examples/` directory
- **Issues**: Report at GitHub repository
- **Contributing**: See `CONTRIBUTING.md`
