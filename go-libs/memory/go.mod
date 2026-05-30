module github.com/aleconstancio/thoth/go-libs/memory

go 1.24

require github.com/aleconstancio/thoth/go-libs/gateway v0.0.0

require github.com/aleconstancio/thoth/go-libs/persona v0.0.0 // indirect

replace (
	github.com/aleconstancio/thoth/go-libs/gateway => ../gateway
	github.com/aleconstancio/thoth/go-libs/persona => ../persona
)
