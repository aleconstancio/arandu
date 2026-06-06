module github.com/aleconstancio/thoth/go-libs/pack

go 1.26.2

require (
	github.com/aleconstancio/thoth/go-libs/maat v0.1.0
	github.com/aleconstancio/thoth/go-libs/persona v0.1.0
	gopkg.in/yaml.v3 v3.0.1
)

replace (
	github.com/aleconstancio/thoth/go-libs/maat => ../maat
	github.com/aleconstancio/thoth/go-libs/persona => ../persona
)
