module github.com/aleconstancio/thoth/cmd/thoth-pack

go 1.26.2

require (
	github.com/aleconstancio/thoth/go-libs/agent v0.3.0
	github.com/aleconstancio/thoth/go-libs/maat v0.1.0
	github.com/aleconstancio/thoth/go-libs/pack v0.1.0
	github.com/aleconstancio/thoth/go-libs/pack/eval v0.1.0
	github.com/aleconstancio/thoth/go-libs/persona v0.1.0
)

replace (
	github.com/aleconstancio/thoth/go-libs/agent => ../../go-libs/agent
	github.com/aleconstancio/thoth/go-libs/maat => ../../go-libs/maat
	github.com/aleconstancio/thoth/go-libs/pack => ../../go-libs/pack
	github.com/aleconstancio/thoth/go-libs/pack/eval => ../../go-libs/pack/eval
	github.com/aleconstancio/thoth/go-libs/persona => ../../go-libs/persona
)
