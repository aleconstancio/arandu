module github.com/aleconstancio/thoth/go-libs/learning

go 1.26.2

require (
	github.com/aleconstancio/thoth/go-libs/agent v0.3.0
	github.com/aleconstancio/thoth/go-libs/identity v0.1.0
	github.com/aleconstancio/thoth/go-libs/memory v0.1.0
	github.com/aleconstancio/thoth/go-libs/minotaur v0.1.0
)

replace (
	github.com/aleconstancio/thoth/go-libs/agent => ../agent
	github.com/aleconstancio/thoth/go-libs/identity => ../identity
	github.com/aleconstancio/thoth/go-libs/memory => ../memory
	github.com/aleconstancio/thoth/go-libs/minotaur => ../minotaur
)

require (
	github.com/aleconstancio/thoth/go-libs/intelligence v0.1.0 // indirect
	github.com/aleconstancio/thoth/go-libs/llmiface v0.1.0 // indirect
)

replace (
	github.com/aleconstancio/thoth/go-libs/agent => ../agent
	github.com/aleconstancio/thoth/go-libs/identity => ../identity
	github.com/aleconstancio/thoth/go-libs/intelligence => ../intelligence
	github.com/aleconstancio/thoth/go-libs/memory => ../memory
	github.com/aleconstancio/thoth/go-libs/minotaur => ../minotaur
)
