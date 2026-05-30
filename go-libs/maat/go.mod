module github.com/aleconstancio/thoth/go-libs/maat

go 1.24

require (
	github.com/aleconstancio/thoth/go-libs/memory v0.0.0
	github.com/google/uuid v1.6.0
	github.com/pkoukk/tiktoken-go v0.1.2
	gopkg.in/yaml.v3 v3.0.1
)

require github.com/dlclark/regexp2 v1.10.0 // indirect

replace github.com/aleconstancio/thoth/go-libs/memory => ../memory
