module github.com/aleconstancio/thoth/go-libs/pack

go 1.26.2

require (
	github.com/aleconstancio/thoth/go-libs/llmiface v0.1.0
	github.com/aleconstancio/thoth/go-libs/maat v0.1.0
	github.com/aleconstancio/thoth/go-libs/minotaur v0.1.0
	github.com/aleconstancio/thoth/go-libs/util/errors v0.0.0
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/aleconstancio/thoth/go-libs/memory v0.1.0 // indirect
	github.com/dlclark/regexp2 v1.10.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/pkoukk/tiktoken-go v0.1.8 // indirect
)

replace (
	github.com/aleconstancio/thoth/go-libs/llmiface => ../llmiface
	github.com/aleconstancio/thoth/go-libs/maat => ../maat
	github.com/aleconstancio/thoth/go-libs/minotaur => ../minotaur
	github.com/aleconstancio/thoth/go-libs/util/errors => ../util/errors
)
