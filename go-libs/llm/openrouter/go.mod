module github.com/aleconstancio/thoth/go-libs/llm/openrouter

go 1.26.2

require (
	github.com/aleconstancio/thoth/go-libs/llm/shared v0.0.0
	github.com/aleconstancio/thoth/go-libs/llmiface v0.0.0
	github.com/aleconstancio/thoth/go-libs/testing/vcr v0.0.0
)

replace (
	github.com/aleconstancio/thoth/go-libs/llm/shared => ../shared
	github.com/aleconstancio/thoth/go-libs/llmiface => ../../llmiface
)

replace github.com/aleconstancio/thoth/go-libs/testing/vcr => ../../testing/vcr
