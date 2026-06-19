module github.com/aleconstancio/thoth/go-libs/auth

go 1.26.2

require (
	github.com/aleconstancio/thoth/go-libs/util/ctxutil v0.0.0
	github.com/golang-jwt/jwt/v5 v5.3.1
)

require golang.org/x/crypto v0.52.0

replace github.com/aleconstancio/thoth/go-libs/util/ctxutil => ../util/ctxutil
