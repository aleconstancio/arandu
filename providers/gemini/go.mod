module github.com/aleconstancio/thoth/go-libs/llm/gemini

go 1.26.2

require (
	github.com/aleconstancio/thoth/go-libs/llm/shared v0.1.0
	github.com/aleconstancio/thoth/go-libs/llmiface v0.1.0
	github.com/aleconstancio/thoth/go-libs/testing/vcr v0.1.0
	github.com/aleconstancio/thoth/go-libs/util/retry v0.1.0
)

replace github.com/aleconstancio/thoth/go-libs/util/retry => ../../util/retry
