// Package apix provides shared API error payload helpers.
package apix

import (
	"net/http"

	"pdserver.local/go-platform/packages/platform/httpx"
)

// ErrorResponse is the standard API error payload.
type ErrorResponse struct {
	Error string `json:"error"`
}

// WriteError emits a consistent JSON error shape for API handlers.
func WriteError(w http.ResponseWriter, status int, message string) {
	httpx.WriteJSON(w, status, ErrorResponse{Error: message})
}
