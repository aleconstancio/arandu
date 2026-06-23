package handler

import (
	"encoding/json"
	"net/http"

	authmw "github.com/aleconstancio/thoth/util/middleware/auth"
)

func writeJSONError(w http.ResponseWriter, statusCode int, code string, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]string{"code": code, "message": message})
}

func getOrganizationID(r *http.Request) string {
	return authmw.GetOrganizationID(r.Context())
}
