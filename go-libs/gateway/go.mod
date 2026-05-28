module github.com/aleconstancio/thoth/go-libs/gateway

go 1.26.2

require (
	github.com/aleconstancio/thoth/go-libs/intelligence v0.0.0
	github.com/aleconstancio/thoth/go-libs/persona v0.0.0
	google.golang.org/genai v1.1.0
)

replace (
	github.com/aleconstancio/thoth/go-libs/intelligence => ../intelligence
	github.com/aleconstancio/thoth/go-libs/persona => ../persona
)
