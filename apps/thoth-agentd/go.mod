module github.com/aleconstancio/thoth/apps/thoth-agentd

go 1.26.2

require (
	github.com/aleconstancio/thoth/go-libs/agent v0.3.0
	github.com/aleconstancio/thoth/go-libs/gateway v0.0.0
	github.com/aleconstancio/thoth/go-libs/health v0.0.0
	github.com/aleconstancio/thoth/go-libs/learning v0.0.0
	github.com/aleconstancio/thoth/go-libs/llm/gemini v0.0.0
	github.com/aleconstancio/thoth/go-libs/llm/openrouter v0.0.0
	github.com/aleconstancio/thoth/go-libs/llmiface v0.1.0
	github.com/aleconstancio/thoth/go-libs/maat v0.1.0
	github.com/aleconstancio/thoth/go-libs/memory v0.1.0
	github.com/aleconstancio/thoth/go-libs/minotaur v0.1.0
	github.com/aleconstancio/thoth/go-libs/session v0.0.0
	github.com/aleconstancio/thoth/go-libs/util/httperror v0.1.0
	github.com/aleconstancio/thoth/go-libs/util/idgen v0.0.0-00010101000000-000000000000
	github.com/aleconstancio/thoth/go-libs/util/middleware v0.0.0
	github.com/aleconstancio/thoth/go-libs/util/middleware/auth v0.0.0
	github.com/aleconstancio/thoth/go-libs/util/middleware/sentry v0.0.0-00010101000000-000000000000
	github.com/aleconstancio/thoth/go-libs/util/sse v0.0.0
	github.com/aleconstancio/thoth/go-libs/util/tracing v0.0.0
	github.com/aleconstancio/thoth/go-libs/worker v0.0.0
	github.com/go-chi/chi/v5 v5.2.1
	github.com/google/uuid v1.6.0
	github.com/invopop/jsonschema v0.14.0
	github.com/lib/pq v1.12.3
	github.com/spf13/cobra v1.10.2
	go.opentelemetry.io/otel v1.44.0
)

require (
	github.com/aleconstancio/thoth/go-libs/auth v0.1.0 // indirect
	github.com/aleconstancio/thoth/go-libs/identity v0.1.0 // indirect
	github.com/aleconstancio/thoth/go-libs/intelligence v0.1.0 // indirect
	github.com/aleconstancio/thoth/go-libs/llm/shared v0.1.0 // indirect
	github.com/bahlo/generic-list-go v0.2.0 // indirect
	github.com/buger/jsonparser v1.1.2 // indirect
	github.com/cenkalti/backoff/v4 v4.3.0 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/dlclark/regexp2 v1.10.0 // indirect
	github.com/getsentry/sentry-go v0.31.1 // indirect
	github.com/go-logr/logr v1.4.3 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/golang-jwt/jwt/v5 v5.3.1 // indirect
	github.com/grpc-ecosystem/grpc-gateway/v2 v2.26.1 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/pb33f/ordered-map/v2 v2.3.1 // indirect
	github.com/pkoukk/tiktoken-go v0.1.8 // indirect
	github.com/spf13/pflag v1.0.9 // indirect
	go.opentelemetry.io/auto/sdk v1.2.1 // indirect
	go.opentelemetry.io/otel/exporters/otlp/otlptrace v1.35.0 // indirect
	go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc v1.35.0 // indirect
	go.opentelemetry.io/otel/metric v1.44.0 // indirect
	go.opentelemetry.io/otel/sdk v1.35.0 // indirect
	go.opentelemetry.io/otel/trace v1.44.0 // indirect
	go.opentelemetry.io/proto/otlp v1.5.0 // indirect
	go.yaml.in/yaml/v4 v4.0.0-rc.2 // indirect
	golang.org/x/crypto v0.52.0 // indirect
	golang.org/x/net v0.54.0 // indirect
	golang.org/x/sys v0.45.0 // indirect
	golang.org/x/text v0.37.0 // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20250218202821-56aae31c358a // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20250218202821-56aae31c358a // indirect
	google.golang.org/grpc v1.71.0 // indirect
	google.golang.org/protobuf v1.36.5 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace (
	github.com/aleconstancio/thoth/go-libs/agent => ../../go-libs/agent
	github.com/aleconstancio/thoth/go-libs/auth => ../../go-libs/auth
	github.com/aleconstancio/thoth/go-libs/gateway => ../../go-libs/gateway
	github.com/aleconstancio/thoth/go-libs/health => ../../go-libs/health
	github.com/aleconstancio/thoth/go-libs/identity => ../../go-libs/identity
	github.com/aleconstancio/thoth/go-libs/intelligence => ../../go-libs/intelligence
	github.com/aleconstancio/thoth/go-libs/learning => ../../go-libs/learning
	github.com/aleconstancio/thoth/go-libs/llm/gemini => ../../go-libs/llm/gemini
	github.com/aleconstancio/thoth/go-libs/llm/openrouter => ../../go-libs/llm/openrouter
	github.com/aleconstancio/thoth/go-libs/llm/shared => ../../go-libs/llm/shared
	github.com/aleconstancio/thoth/go-libs/llmiface => ../../go-libs/llmiface
	github.com/aleconstancio/thoth/go-libs/maat => ../../go-libs/maat
	github.com/aleconstancio/thoth/go-libs/memory => ../../go-libs/memory
	github.com/aleconstancio/thoth/go-libs/minotaur => ../../go-libs/minotaur
	github.com/aleconstancio/thoth/go-libs/session => ../../go-libs/session
	github.com/aleconstancio/thoth/go-libs/util/httperror => ../../go-libs/util/httperror
	github.com/aleconstancio/thoth/go-libs/util/idgen => ../../go-libs/util/idgen
	github.com/aleconstancio/thoth/go-libs/util/middleware => ../../go-libs/util/middleware
	github.com/aleconstancio/thoth/go-libs/util/middleware/auth => ../../go-libs/util/middleware/auth
	github.com/aleconstancio/thoth/go-libs/util/middleware/sentry => ../../go-libs/util/middleware/sentry
	github.com/aleconstancio/thoth/go-libs/util/sse => ../../go-libs/util/sse
	github.com/aleconstancio/thoth/go-libs/util/tracing => ../../go-libs/util/tracing
	github.com/aleconstancio/thoth/go-libs/worker => ../../go-libs/worker
)
