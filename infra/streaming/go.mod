module github.com/aleconstancio/thoth/go-libs/streaming

go 1.26.2

require (
	github.com/aleconstancio/thoth/go-libs/agent v0.1.0
	github.com/aleconstancio/thoth/go-libs/llmiface v0.1.0
)

replace (
	github.com/aleconstancio/thoth/go-libs/agent => ../agent
	github.com/aleconstancio/thoth/go-libs/llmiface => ../llmiface
)
