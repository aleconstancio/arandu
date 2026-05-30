module {{PROJECT_NAME}}/backend

go 1.25.0

require (
	github.com/aleconstancio/thoth/go-libs/auth v0.1.0
	github.com/aleconstancio/thoth/go-libs/db v0.1.0
	github.com/aleconstancio/thoth/go-libs/maat v0.1.0
	github.com/aleconstancio/thoth/go-libs/util/httperror v0.1.0
	github.com/aleconstancio/thoth/go-libs/util/idgen v0.1.0
	github.com/aleconstancio/thoth/go-libs/util/middleware v0.1.0
	github.com/aleconstancio/thoth/go-libs/util/middleware/auth v0.1.0
	github.com/aleconstancio/thoth/go-libs/util/sse v0.1.0
	github.com/aleconstancio/thoth/go-libs/worker v0.1.0
	github.com/go-chi/chi/v5 v5.2.1
	github.com/lib/pq v1.12.3
)

replace (
	github.com/aleconstancio/thoth/go-libs/auth => ../../thoth/go-libs/auth
	github.com/aleconstancio/thoth/go-libs/db => ../../thoth/go-libs/db
	github.com/aleconstancio/thoth/go-libs/maat => ../../thoth/go-libs/maat
	github.com/aleconstancio/thoth/go-libs/util/httperror => ../../thoth/go-libs/util/httperror
	github.com/aleconstancio/thoth/go-libs/util/idgen => ../../thoth/go-libs/util/idgen
	github.com/aleconstancio/thoth/go-libs/util/middleware => ../../thoth/go-libs/util/middleware
	github.com/aleconstancio/thoth/go-libs/util/middleware/auth => ../../thoth/go-libs/util/middleware/auth
	github.com/aleconstancio/thoth/go-libs/util/sse => ../../thoth/go-libs/util/sse
	github.com/aleconstancio/thoth/go-libs/worker => ../../thoth/go-libs/worker
)
