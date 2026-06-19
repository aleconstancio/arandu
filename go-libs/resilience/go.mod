module github.com/aleconstancio/thoth/go-libs/resilience

go 1.26.2

require (
	github.com/aleconstancio/thoth/go-libs/gateway v0.1.0
	github.com/aleconstancio/thoth/go-libs/llm/shared v0.1.0
	github.com/aleconstancio/thoth/go-libs/llmiface v0.1.0
)

replace (
	github.com/aleconstancio/thoth/go-libs/gateway => ../gateway
	github.com/aleconstancio/thoth/go-libs/llm/shared => ../llm/shared
	github.com/aleconstancio/thoth/go-libs/llmiface => ../llmiface
)
