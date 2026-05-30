module github.com/aleconstancio/thoth/apps/thoth-api

go 1.25.0

require (
	github.com/aleconstancio/thoth/go-libs/auth v0.0.0
	github.com/aleconstancio/thoth/go-libs/db v0.0.0-00010101000000-000000000000
	github.com/aleconstancio/thoth/go-libs/util/httperror v0.0.0-00010101000000-000000000000
	github.com/aleconstancio/thoth/go-libs/util/idgen v0.0.0-00010101000000-000000000000
	github.com/aleconstancio/thoth/go-libs/util/middleware v0.0.0-00010101000000-000000000000
	github.com/aleconstancio/thoth/go-libs/util/middleware/auth v0.0.0-00010101000000-000000000000
	github.com/aleconstancio/thoth/go-libs/util/sse v0.0.0-00010101000000-000000000000
	github.com/aleconstancio/thoth/go-libs/util/tracing v0.0.0-00010101000000-000000000000
	github.com/aleconstancio/thoth/go-libs/worker v0.0.0
	github.com/go-chi/chi/v5 v5.2.1
	github.com/lib/pq v1.12.3
)

require (
	github.com/golang-jwt/jwt/v5 v5.3.1 // indirect
	github.com/google/uuid v1.6.0 // indirect
	golang.org/x/crypto v0.52.0 // indirect
)

replace (
	github.com/aleconstancio/thoth/go-libs/auth => ../../go-libs/auth
	github.com/aleconstancio/thoth/go-libs/db => ../../go-libs/db
	github.com/aleconstancio/thoth/go-libs/util/env => ../../go-libs/util/env
	github.com/aleconstancio/thoth/go-libs/util/httperror => ../../go-libs/util/httperror
	github.com/aleconstancio/thoth/go-libs/util/idgen => ../../go-libs/util/idgen
	github.com/aleconstancio/thoth/go-libs/util/middleware => ../../go-libs/util/middleware
	github.com/aleconstancio/thoth/go-libs/util/middleware/auth => ../../go-libs/util/middleware/auth
	github.com/aleconstancio/thoth/go-libs/util/sse => ../../go-libs/util/sse
	github.com/aleconstancio/thoth/go-libs/util/tracing => ../../go-libs/util/tracing
	github.com/aleconstancio/thoth/go-libs/worker => ../../go-libs/worker
)
