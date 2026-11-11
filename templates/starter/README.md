# Arandu Starter Template

A minimal agent built with the [Arandu](https://github.com/urupedev/arandu) Go framework.

## Quick Start

```bash
# 1. Set your API key
export OPENROUTER_API_KEY=sk-or-...

# 2. Run with Docker
docker compose up --build

# 3. Test
curl http://localhost:8060/health
```

## Local Development

```bash
# Install Go 1.24+
go run .
```

## Project Structure

```
.
├── main.go          # Agent entry point
├── arandu.yaml       # Configuration
├── pack/            # Domain pack (personas, tools)
│   ├── pack.yaml
│   ├── personas/
│   └── tools/
├── Dockerfile
└── docker-compose.yml
```

## Configuration

Edit `arandu.yaml` or use environment variables:

| Variable | Description |
|---|---|
| `OPENROUTER_API_KEY` | OpenRouter API key |
| `DATABASE_URL` | PostgreSQL connection string |

## API Endpoints

| Method | Path | Description |
|---|---|---|
| `GET` | `/health` | Health check |
| `POST` | `/api/v1/agent/chat` | Send a chat message |
| `GET` | `/api/v1/agent/chat/{id}/stream` | Stream responses (SSE) |
