module github.com/aleconstancio/thoth/cmd/thoth-pack

go 1.26.2

require (
	github.com/aleconstancio/thoth/go-libs/maat v0.1.0
	github.com/aleconstancio/thoth/go-libs/pack v0.1.0
	github.com/aleconstancio/thoth/go-libs/pack/eval v0.1.0
	github.com/aleconstancio/thoth/go-libs/minotaur v0.1.0
)

require (
	github.com/aleconstancio/thoth/go-libs/agent v0.3.0 // indirect
	github.com/aleconstancio/thoth/go-libs/llmiface v0.1.0 // indirect
	github.com/aleconstancio/thoth/go-libs/memory v0.1.0 // indirect
	github.com/dlclark/regexp2 v1.10.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/pkoukk/tiktoken-go v0.1.8 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace (
	github.com/aleconstancio/thoth/go-libs/agent => ../../go-libs/agent
	github.com/aleconstancio/thoth/go-libs/maat => ../../go-libs/maat
	github.com/aleconstancio/thoth/go-libs/pack => ../../go-libs/pack
	github.com/aleconstancio/thoth/go-libs/pack/eval => ../../go-libs/pack/eval
	github.com/aleconstancio/thoth/go-libs/minotaur => ../../go-libs/minotaur
)
