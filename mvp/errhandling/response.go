package errhandling

import (
	"encoding/json"
	"net/http"
)

// ErrorResponse is the standard JSON schema returned to clients on error.
type ErrorResponse struct {
	Error   ErrorDetail `json:"error"`
	RequestID string   `json:"request_id,omitempty"`
}

// ErrorDetail holds code, message, and optional details.
type ErrorDetail struct {
	Code    string         `json:"code"`              // Same as Kind, e.g. "validation", "timeout"
	Message string         `json:"message"`           // Client-safe message
	Details map[string]any `json:"details,omitempty"` // Optional extra (e.g. validation fields)
}

// WriteErrorResponse sets status and writes ErrorResponse as JSON to w.
func WriteErrorResponse(w http.ResponseWriter, err error, requestID string) {
	code := HTTPStatus(err)
	if code <= 0 {
		code = http.StatusInternalServerError
	}
	msg := ClientMessage(err)
	kind := KindOf(err)
	resp := ErrorResponse{
		Error: ErrorDetail{
			Code:    string(kind),
			Message: msg,
		},
		RequestID: requestID,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(resp)
}

// WriteErrorResponseWithDetails writes ErrorResponse with optional details map.
func WriteErrorResponseWithDetails(w http.ResponseWriter, err error, requestID string, details map[string]any) {
	code := HTTPStatus(err)
	if code <= 0 {
		code = http.StatusInternalServerError
	}
	resp := ErrorResponse{
		Error: ErrorDetail{
			Code:    string(KindOf(err)),
			Message: ClientMessage(err),
			Details: details,
		},
		RequestID: requestID,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(resp)
}
