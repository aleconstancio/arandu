# httperror - Structured HTTP Error Responses

Package `httperror` (github.com/aleconstancio/thoth/go-libs/util/httperror) provides structured JSON error response helpers.

## Types

```go
type ErrorResponse struct {
    Code    string `json:"code"`
    Message string `json:"message"`
}
```

## Functions

- `SendError(w, code, message, status)` - Sends a structured JSON error response
- `SendInternalError(w, r, code, err, status)` - Logs error and sends generic internal error
- `WriteJSON(w, status, v)` - Writes any value as JSON response

## Usage

```go
import "github.com/aleconstancio/thoth/go-libs/util/httperror"

httperror.SendError(w, "NOT_FOUND", "user not found", http.StatusNotFound)
httperror.SendInternalError(w, r, "INTERNAL", err, http.StatusInternalServerError)
```
