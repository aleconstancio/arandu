module github.com/aleconstancio/thoth/go-libs/maat

go 1.26.2

require (
	github.com/aleconstancio/thoth/go-libs/memory v0.0.0
	github.com/google/uuid v1.6.0
	github.com/pkoukk/tiktoken-go v0.1.8
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/dlclark/regexp2 v1.10.0 // indirect
	github.com/kr/text v0.2.0 // indirect
)

replace github.com/aleconstancio/thoth/go-libs/memory => ../memory
