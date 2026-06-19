package httperror

import (
	"encoding/json"
	"net/http"
)

func DecodeBody(r *http.Request, maxBytes int64, v any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, maxBytes)
	return json.NewDecoder(r.Body).Decode(v)
}
