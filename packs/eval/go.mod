module github.com/aleconstancio/thoth/go-libs/pack/eval

go 1.26.2

require (
	github.com/aleconstancio/thoth/go-libs/agent v0.3.0
	github.com/aleconstancio/thoth/go-libs/maat v0.1.0
	github.com/aleconstancio/thoth/go-libs/pack v0.1.0
	github.com/aleconstancio/thoth/go-libs/minotaur v0.1.0
)

require (
	github.com/aleconstancio/thoth/go-libs/intelligence v0.1.0 // indirect
	github.com/aleconstancio/thoth/go-libs/llmiface v0.1.0 // indirect
	github.com/aleconstancio/thoth/go-libs/memory v0.1.0 // indirect
	github.com/dlclark/regexp2 v1.10.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/pkoukk/tiktoken-go v0.1.8 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace (
	github.com/aleconstancio/thoth/go-libs/agent => ../../agent
	github.com/aleconstancio/thoth/go-libs/intelligence => ../../intelligence
	github.com/aleconstancio/thoth/go-libs/llmiface => ../../llmiface
	github.com/aleconstancio/thoth/go-libs/maat => ../../maat
	github.com/aleconstancio/thoth/go-libs/memory => ../../memory
	github.com/aleconstancio/thoth/go-libs/pack => ..
	github.com/aleconstancio/thoth/go-libs/minotaur => ../../minotaur
)
