module github.com/aleconstancio/thoth/go-libs/util/middleware/auth

go 1.26.2

require (
	github.com/aleconstancio/thoth/go-libs/auth v0.1.0
	github.com/aleconstancio/thoth/go-libs/util/httperror v0.1.0
)

require (
	github.com/golang-jwt/jwt/v5 v5.3.1 // indirect
	golang.org/x/crypto v0.52.0 // indirect
)

replace (
	github.com/aleconstancio/thoth/go-libs/auth => ../../../auth
	github.com/aleconstancio/thoth/go-libs/util/httperror => ../../httperror
)
