package errhandling

import "errors"

// Kind classifies errors for handling and client response.
type Kind string

const (
	KindValidation   Kind = "validation"   // Invalid input, bad request
	KindNotFound     Kind = "not_found"    // Resource or entity not found
	KindTimeout      Kind = "timeout"     // Operation exceeded time limit
	KindUnavailable  Kind = "unavailable" // Service/dependency unavailable
	KindInternal     Kind = "internal"    // Unexpected server error
	KindConflict     Kind = "conflict"    // State conflict (e.g. duplicate)
	KindUnauthorized Kind = "unauthorized" // Auth/permission failure
	KindRateLimit    Kind = "rate_limit"  // Too many requests
)

// ClassifiedError carries a kind and optional HTTP status for API responses.
type ClassifiedError struct {
	Kind   Kind
	Msg    string
	Cause  error
	Status int // 0 = use default for Kind
}

func (e *ClassifiedError) Error() string {
	if e.Cause != nil {
		return e.Msg + ": " + e.Cause.Error()
	}
	return e.Msg
}

func (e *ClassifiedError) Unwrap() error { return e.Cause }

// NewValidation creates a validation (400) error.
func NewValidation(msg string, cause error) *ClassifiedError {
	return &ClassifiedError{Kind: KindValidation, Msg: msg, Cause: cause, Status: 400}
}

// NewNotFound creates a not-found (404) error.
func NewNotFound(msg string, cause error) *ClassifiedError {
	return &ClassifiedError{Kind: KindNotFound, Msg: msg, Cause: cause, Status: 404}
}

// NewTimeout creates a timeout (408/504) error.
func NewTimeout(msg string, cause error) *ClassifiedError {
	return &ClassifiedError{Kind: KindTimeout, Msg: msg, Cause: cause, Status: 408}
}

// NewUnavailable creates an unavailable (503) error.
func NewUnavailable(msg string, cause error) *ClassifiedError {
	return &ClassifiedError{Kind: KindUnavailable, Msg: msg, Cause: cause, Status: 503}
}

// NewInternal creates an internal (500) error.
func NewInternal(msg string, cause error) *ClassifiedError {
	return &ClassifiedError{Kind: KindInternal, Msg: msg, Cause: cause, Status: 500}
}

// NewConflict creates a conflict (409) error.
func NewConflict(msg string, cause error) *ClassifiedError {
	return &ClassifiedError{Kind: KindConflict, Msg: msg, Cause: cause, Status: 409}
}

// Classify maps an error to a ClassifiedError if not already classified.
func Classify(err error, defaultKind Kind, defaultMsg string) *ClassifiedError {
	if err == nil {
		return nil
	}
	var ce *ClassifiedError
	if errors.As(err, &ce) {
		return ce
	}
	return &ClassifiedError{Kind: defaultKind, Msg: defaultMsg, Cause: err, Status: statusForKind(defaultKind)}
}

// ClassifyOrWrap wraps err with defaultKind/defaultMsg when not nil.
func ClassifyOrWrap(err error, defaultKind Kind, defaultMsg string) error {
	if err == nil {
		return nil
	}
	return Classify(err, defaultKind, defaultMsg)
}

func statusForKind(k Kind) int {
	switch k {
	case KindValidation:
		return 400
	case KindUnauthorized:
		return 401
	case KindNotFound:
		return 404
	case KindConflict:
		return 409
	case KindTimeout:
		return 408
	case KindRateLimit:
		return 429
	case KindUnavailable:
		return 503
	default:
		return 500
	}
}

// IsRetryable returns true for errors that are typically retryable (timeout, unavailable, rate limit).
func IsRetryable(err error) bool {
	if err == nil {
		return false
	}
	var ce *ClassifiedError
	if errors.As(err, &ce) {
		switch ce.Kind {
		case KindTimeout, KindUnavailable, KindRateLimit:
			return true
		}
	}
	return false
}

// ClientMessage returns a safe, user-facing message for the error (no internal details).
func ClientMessage(err error) string {
	if err == nil {
		return ""
	}
	var ce *ClassifiedError
	if errors.As(err, &ce) {
		if ce.Msg != "" {
			return ce.Msg
		}
		return clientMessageForKind(ce.Kind)
	}
	return "An unexpected error occurred. Please try again later."
}

func clientMessageForKind(k Kind) string {
	switch k {
	case KindValidation:
		return "Invalid request. Please check your input."
	case KindNotFound:
		return "The requested resource was not found."
	case KindTimeout:
		return "The request took too long. Please try again."
	case KindUnavailable:
		return "Service is temporarily unavailable. Please try again later."
	case KindInternal:
		return "An unexpected error occurred. Please try again later."
	case KindConflict:
		return "The request could not be completed due to a conflict."
	case KindUnauthorized:
		return "You are not authorized to perform this action."
	case KindRateLimit:
		return "Too many requests. Please slow down and try again."
	default:
		return "An unexpected error occurred. Please try again later."
	}
}

// HTTPStatus returns the status code for the error (500 if unknown).
func HTTPStatus(err error) int {
	if err == nil {
		return 0
	}
	var ce *ClassifiedError
	if errors.As(err, &ce) && ce.Status > 0 {
		return ce.Status
	}
	return statusForKind(KindInternal)
}

// KindOf returns the Kind of err, or KindInternal if not classified.
func KindOf(err error) Kind {
	if err == nil {
		return ""
	}
	var ce *ClassifiedError
	if errors.As(err, &ce) {
		return ce.Kind
	}
	return KindInternal
}

// Ensure ClassifiedError is fully compatible with error interface and unwrap.
var _ interface{ Unwrap() error } = (*ClassifiedError)(nil)
