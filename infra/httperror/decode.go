package httperror

import (
	"encoding/json"
	"net/http"
)

// DefaultMaxBodySize is the default maximum request body size (10 MiB) used by
// DecodeWithLimit when no explicit limit is provided.
const DefaultMaxBodySize int64 = 10 << 20

// Decode reads and decodes the request body into v without size limits.
// Prefer DecodeWithLimit for untrusted input to prevent memory exhaustion.
func Decode(r *http.Request, v any) error {
	return json.NewDecoder(r.Body).Decode(v)
}

// DecodeWithLimit reads and decodes the request body into v, enforcing a
// maximum body size. If limit is zero, DefaultMaxBodySize is used. When the
// body exceeds the limit the error is returned wrapped by http.MaxBytesError.
func DecodeWithLimit(r *http.Request, limit int64, v any) error {
	if limit <= 0 {
		limit = DefaultMaxBodySize
	}
	r.Body = http.MaxBytesReader(nil, r.Body, limit)
	return json.NewDecoder(r.Body).Decode(v)
}

// DecodeBody reads and decodes the request body into v, enforcing a maximum
// body size via MaxBytesReader. The ResponseWriter is passed so the limit
// error can be reported to the client when the body is too large.
func DecodeBody(w http.ResponseWriter, r *http.Request, maxBytes int64, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	return json.NewDecoder(r.Body).Decode(v)
}
