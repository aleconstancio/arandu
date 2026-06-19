module github.com/aleconstancio/thoth/go-libs/budget

go 1.26.2

require github.com/aleconstancio/thoth/go-libs/util/idgen v0.0.0

require github.com/google/uuid v1.6.0 // indirect

replace github.com/aleconstancio/thoth/go-libs/util/idgen => ../util/idgen
