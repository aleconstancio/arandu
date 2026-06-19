---
name: go-best-practices
description: Go workspace patterns, error handling, interfaces, testing, and concurrency. Use when writing or reviewing Go code.
---

# Go Best Practices

## Error Handling

Use structured errors with context:

```go
import "errors"

var (
    ErrNotFound     = errors.New("not found")
    ErrUnauthorized = errors.New("unauthorized")
)

// Wrap with context
func GetUser(id string) (*User, error) {
    user, err := db.FindByID(id)
    if err != nil {
        return nil, fmt.Errorf("get user %s: %w", id, ErrNotFound)
    }
    return user, nil
}
```

Patterns:
- Return errors, don't panic
- Use `errors.Is()` and `errors.As()` for checking
- Wrap errors with `fmt.Errorf("context: %w", err)`
- Define sentinel errors as package-level vars
- Use structured error types for complex cases

## Interfaces

Define interfaces at the consumer, not the producer:

```go
// In the package that USES the interface
type UserRepository interface {
    FindByID(ctx context.Context, id string) (*User, error)
    Save(ctx context.Context, user *User) error
}

// In the package that IMPLEMENTS the interface
type PostgresUserRepo struct { /* ... */ }

func (r *PostgresUserRepo) FindByID(ctx context.Context, id string) (*User, error) {
    // implementation
}
```

Key rules:
- Small interfaces (1-3 methods)
- Accept interfaces, return structs
- Interface satisfaction is implicit (no `implements` keyword)
- Use `any` for truly generic constraints

## Go Workspace

When using `go.work`:
- Each module has its own `go.mod`
- Use `replace` directives for local development
- Cross-module imports use the module path, not relative paths
- Run `go work sync` after changing dependencies

## Functional Options

Configure structs with option functions:

```go
type Server struct {
    addr    string
    port    int
    timeout time.Duration
}

type Option func(*Server)

func WithPort(port int) Option {
    return func(s *Server) { s.port = port }
}

func WithTimeout(d time.Duration) Option {
    return func(s *Server) { s.timeout = d }
}

func NewServer(addr string, opts ...Option) *Server {
    s := &Server{addr: addr, port: 8080, timeout: 30 * time.Second}
    for _, opt := range opts {
        opt(s)
    }
    return s
}
```

## Testing

- Table-driven tests
- `testing.T` for unit tests
- `testing.Short()` to skip long tests
- Use `testify/assert` sparingly — stdlib assertions are fine
- Benchmark with `testing.B`
- Test interfaces, not implementations

```go
func TestUserRepository(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        want    *User
        wantErr error
    }{
        {"valid id", "123", &User{ID: "123"}, nil},
        {"empty id", "", nil, ErrNotFound},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := repo.FindByID(context.Background(), tt.input)
            if !errors.Is(err, tt.wantErr) {
                t.Errorf("FindByID() error = %v, want %v", err, tt.wantErr)
            }
            if got != tt.want {
                t.Errorf("FindByID() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

## Concurrency

- Use channels for communication, mutexes for protection
- `context.Context` for cancellation and timeouts
- `sync.WaitGroup` for coordinating goroutines
- `errgroup` for concurrent operations with error handling
- Never start goroutines without a way to stop them

## Code Organization

- One file per concern
- Package names are lowercase, single-word
- Unexported functions/methods by default
- Export only what's needed by consumers
- `internal/` for private packages
