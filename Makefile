.PHONY: dev dev-web dev-docs build lint format check test test-go test-js clean install

# Development
dev: dev-web

dev-web:
	bun run dev:web

dev-docs:
	bun run dev:docs

# Build
build:
	bun run build:all

# Install
install:
	bun install

# Lint & Format
lint: lint-js lint-go

lint-js:
	biome check .

lint-go:
	cd go-libs && go work vendor 2>/dev/null || true
	golangci-lint run ./...

format: format-js format-go

format-js:
	biome check --write .

format-go:
	gofmt -w go-libs/
	goimports -w -local github.com/aleconstancio/thoth go-libs/

# Typecheck
check:
	bun run --filter "*" check 2>/dev/null || true
	cd go-libs && go vet ./...

# Test
test: test-js test-go

test-js:
	bun run --filter "*" test 2>/dev/null || true

test-go:
	@for dir in go-libs/maat go-libs/util/env go-libs/util/idgen go-libs/util/ctxutil \
		go-libs/util/brformat go-libs/util/timeutil go-libs/util/httperror; do \
		echo "=== Testing $$dir ==="; \
		(cd $$dir && GOWORK=off go test ./...) || exit 1; \
	done

# Clean
clean:
	rm -rf apps/thoth-web/.svelte-kit apps/thoth-web/build
	rm -rf apps/thoth-docs/.svelte-kit apps/thoth-docs/build
	rm -rf libs/ui/dist libs/ui/node_modules/.cache
