module github.com/aleconstancio/thoth/go-libs/agent

go 1.26.2

require (
	github.com/aleconstancio/thoth/go-libs/gateway v0.1.0
	github.com/aleconstancio/thoth/go-libs/identity v0.1.0
	github.com/aleconstancio/thoth/go-libs/intelligence v0.1.0
	github.com/aleconstancio/thoth/go-libs/llmiface v0.1.0
	github.com/aleconstancio/thoth/go-libs/persona v0.1.0
)

replace (
	github.com/aleconstancio/thoth/go-libs/gateway => ../gateway
	github.com/aleconstancio/thoth/go-libs/identity => ../identity
	github.com/aleconstancio/thoth/go-libs/intelligence => ../intelligence
	github.com/aleconstancio/thoth/go-libs/llmiface => ../llmiface
	github.com/aleconstancio/thoth/go-libs/persona => ../persona
)

