module github.com/aleconstancio/thoth/go-libs/gateway

go 1.26.2

require (
	github.com/aleconstancio/thoth/go-libs/llmiface v0.1.0
	github.com/aleconstancio/thoth/go-libs/memory v0.1.0
)

replace (
	github.com/aleconstancio/thoth/go-libs/llmiface => ../llmiface
	github.com/aleconstancio/thoth/go-libs/memory => ../memory
)
