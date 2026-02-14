// Package errhandling implements structured error classification and handling for the A2A + MCP system,
// providing consistent error responses, HTTP status mapping, and retry decision logic.
//
// # Overview
//
// This package standardizes error handling across the system by:
//   - Classifying errors into well-defined categories
//   - Mapping errors to appropriate HTTP status codes
//   - Providing client-friendly error messages
//   - Determining which errors are retryable
//   - Integrating with resilience patterns
//
// # Error Classification
//
// Errors are classified into 8 kinds:
//
//	validation (400): Invalid input, bad request parameters
//	not_found (404): Resource or entity not found
//	timeout (408): Operation exceeded time limit
//	unavailable (503): Service/dependency unavailable
//	internal (500): Unexpected server error
//	conflict (409): State conflict (e.g., duplicate)
//	unauthorized (401): Auth/permission failure
//	rate_limit (429): Too many requests
//
// # Design Decisions
//
// 1. Explicit Error Kinds: Predefined error categories provide:
//   - Consistent error handling across services
//   - Clear retry semantics (which errors to retry)
//   - Proper HTTP status code mapping
//   - Better observability and monitoring
//
// 2. ClassifiedError Type: Wraps errors with metadata:
//   - Kind: Error category for handling logic
//   - Msg: Human-readable description
//   - Cause: Underlying error for debugging
//   - Status: HTTP status code override
//
// 3. Client-Friendly Messages: Separates internal and external messages:
//   - Internal: Detailed error for logging/debugging
//   - External: Safe, user-facing message
//   - Prevents information leakage
//   - Improves user experience
//
// 4. Retryable Error Detection: Automatic retry decision:
//   - Timeout, unavailable, rate_limit → retryable
//   - Validation, not_found, unauthorized → not retryable
//   - Integrates with resilience.RetryConfig
//
// 5. Error Wrapping: Uses Go 1.13+ error wrapping:
//   - Preserves error chain with Unwrap()
//   - Compatible with errors.Is() and errors.As()
//   - Maintains context through call stack
//
// # Usage Examples
//
// Creating classified errors:
//
//	// Validation error
//	err := errhandling.NewValidation("invalid email format", nil)
//
//	// Not found error
//	err := errhandling.NewNotFound("agent not found", nil)
//
//	// Timeout error with cause
//	err := errhandling.NewTimeout("operation timed out", context.DeadlineExceeded)
//
// Classifying existing errors:
//
//	// Classify unknown error
//	classified := errhandling.Classify(err, errhandling.KindInternal, "operation failed")
//
//	// Get error kind
//	kind := errhandling.KindOf(err) // Returns Kind
//
// HTTP response handling:
//
//	// Get HTTP status code
//	status := errhandling.HTTPStatus(err) // Returns 400, 404, 500, etc.
//
//	// Get client-safe message
//	msg := errhandling.ClientMessage(err)
//
//	// Write HTTP error response
//	w.WriteHeader(errhandling.HTTPStatus(err))
//	json.NewEncoder(w).Encode(map[string]string{
//	    "error": errhandling.ClientMessage(err),
//	})
//
// Retry decision:
//
//	if errhandling.IsRetryable(err) {
//	    // Retry the operation
//	    return retry.Do(ctx, operation)
//	}
//	return err // Don't retry
//
// # Integration with Resilience
//
// The errhandling package integrates with resilience patterns:
//
//	retry := resilience.RetryConfig{
//	    MaxAttempts: 3,
//	    RetryIf: errhandling.IsRetryable, // Use error classification
//	}
//	err := retry.Do(ctx, func() error {
//	    result, err := callService()
//	    if err != nil {
//	        return errhandling.Classify(err, errhandling.KindUnavailable, "service call failed")
//	    }
//	    return nil
//	})
//
// # HTTP Status Code Mapping
//
// Error kinds map to standard HTTP status codes:
//
//	validation    → 400 Bad Request
//	unauthorized  → 401 Unauthorized
//	not_found     → 404 Not Found
//	timeout       → 408 Request Timeout
//	conflict      → 409 Conflict
//	rate_limit    → 429 Too Many Requests
//	unavailable   → 503 Service Unavailable
//	internal      → 500 Internal Server Error
//
// # Client Message Strategy
//
// Client messages are safe, generic descriptions:
//   - No stack traces or internal details
//   - No sensitive information (IDs, paths, etc.)
//   - Actionable guidance when possible
//   - Consistent tone and format
//
// Examples:
//   - validation: "Invalid request. Please check your input."
//   - not_found: "The requested resource was not found."
//   - timeout: "The request took too long. Please try again."
//   - unavailable: "Service is temporarily unavailable. Please try again later."
//
// # Error Logging
//
// Classified errors should be logged with full context:
//
//	logger.Error("operation failed",
//	    "kind", errhandling.KindOf(err),
//	    "status", errhandling.HTTPStatus(err),
//	    "error", err.Error(),
//	    "client_message", errhandling.ClientMessage(err),
//	)
//
// # Thread Safety
//
// All functions are thread-safe:
//   - ClassifiedError is immutable after creation
//   - Functions are stateless
//   - Safe for concurrent use
//
// # Testing
//
// Comprehensive test coverage:
//   - errors_test.go: Error classification and mapping
//   - Tests all error kinds and status codes
//   - Tests error wrapping and unwrapping
//   - Tests retry decision logic
//
// # Best Practices
//
// 1. Classify at boundaries: Classify errors when crossing service boundaries
// 2. Preserve cause: Always pass underlying error as cause
// 3. Use specific kinds: Choose most specific error kind
// 4. Log full errors: Log complete error chain for debugging
// 5. Return safe messages: Never expose internal details to clients
// 6. Test error paths: Verify error handling in tests
//
// # Future Enhancements
//
// - Error codes for programmatic handling
// - Localized error messages
// - Error aggregation for batch operations
// - Structured error details (field-level validation)
// - Error correlation IDs
// - Error metrics and monitoring
// - Custom error kinds per service
package errhandling
