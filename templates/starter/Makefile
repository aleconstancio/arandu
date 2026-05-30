.PHONY: dev dev-web dev-api build lint test clean

# Start development servers
dev:
	@echo "Starting development servers..."
	@trap 'kill 0' EXIT; \
		(cd backend && go run ./cmd/api/main.go) & \
		(cd web && bun run dev)

dev-web:
	bun run dev

dev-api:
	cd backend && go run ./cmd/api/main.go

# Build
build:
	cd web && bun run build
	cd backend && go build -o bin/api ./cmd/api/main.go

# Lint
lint:
	cd backend && golangci-lint run ./...
	bun run lint

# Test
test:
	cd backend && go test ./...
	bun run test

# Docker
docker-build:
	docker compose build

docker-up:
	docker compose up -d

docker-down:
	docker compose down

# Clean
clean:
	rm -rf web/build backend/bin
