# Simple Agent

Minimal Arandu agent with no tools or domain packs.

## Running

```bash
export OPENROUTER_API_KEY=sk-or-v1-your-key
go run .
```

The server starts on `http://localhost:8060`.

## Usage

```bash
# Chat
curl -X POST http://localhost:8060/api/v1/agent/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "Hello, what can you do?"}'

# Health check
curl http://localhost:8060/health
```

## What's included

- OpenRouter LLM provider
- In-memory session store
- Permissive content gating
- No tools or domain packs
