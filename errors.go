package pawpado

import "fmt"

// Error is the typed error returned by every operation in this package.
//
// Three sub-kinds, distinguished by Code prefix:
//
//   - HTTP envelope errors from the Pawpado API surface this with the
//     server-side .code (e.g. "INSUFFICIENT_CREDITS"), .Status set to the
//     HTTP code, and .RequestID populated from the response meta.
//   - Auth / refresh failures use codes like "MISSING_TOKEN",
//     "SESSION_NOT_FOUND", "NO_REFRESH_TOKEN", "REFRESH_FAILED".
//   - Transport failures use "NETWORK_ERROR".
//
// Mirrors the Node SDK's PawpadoError / ApiError split and the Python
// SDK's PawpadoError / PawpadoAuthError / RefreshError / NetworkError.
// In Go a single typed error with .Code is more idiomatic than four
// classes — callers branch on Code or use errors.As.
type Error struct {
	Code      string
	Message   string
	Status    int    // HTTP status code; 0 for transport / auth errors.
	RequestID string // From response meta.requestId; empty if absent.
	Details   any    // Server-supplied error.details, if any.
}

func (e *Error) Error() string {
	if e.Status != 0 {
		return fmt.Sprintf("pawpado: %s (HTTP %d): %s", e.Code, e.Status, e.Message)
	}
	return fmt.Sprintf("pawpado: %s: %s", e.Code, e.Message)
}

func newErr(code, message string) *Error {
	return &Error{Code: code, Message: message}
}

func newHTTPErr(code, message string, status int, requestID string, details any) *Error {
	return &Error{
		Code:      code,
		Message:   message,
		Status:    status,
		RequestID: requestID,
		Details:   details,
	}
}
