module github.com/aleconstancio/thoth/go-libs/video

go 1.26.2

require github.com/aleconstancio/thoth/go-libs/gateway v0.1.0

require github.com/aleconstancio/thoth/go-libs/llmiface v0.1.0 // indirect

replace github.com/aleconstancio/thoth/go-libs/gateway => ../gateway

replace github.com/aleconstancio/thoth/go-libs/llmiface => ../llmiface
