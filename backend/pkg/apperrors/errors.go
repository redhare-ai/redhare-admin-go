package apperrors

import (
	stderrors "errors"
	"fmt"
)

// SupportPackageIsVersion1 keeps compatibility with protoc-gen-go-errors output.
const SupportPackageIsVersion1 = true

// Error is a lightweight application error with HTTP-like code and reason.
type Error struct {
	Code     int32
	Reason   string
	Message  string
	Metadata map[string]string
	cause    error
}

// Error implements the Error method.
func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	if e.Message != "" {
		return e.Message
	}
	if e.Reason != "" {
		return e.Reason
	}
	return fmt.Sprintf("error code %d", e.Code)
}

// Unwrap returns the underlying cause, enabling errors.Is/As chains.
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

// WithMetadata returns a shallow copy of the error with the given key-value added to metadata.
func (e *Error) WithMetadata(key, value string) *Error {
	if e == nil {
		return nil
	}
	md := make(map[string]string, len(e.Metadata)+1)
	for k, v := range e.Metadata {
		md[k] = v
	}
	md[key] = value
	return &Error{
		Code:     e.Code,
		Reason:   e.Reason,
		Message:  e.Message,
		Metadata: md,
		cause:    e.cause,
	}
}

// --- Constructors ---

func New(code int, reason, message string) *Error {
	return &Error{
		Code:    int32(code),
		Reason:  reason,
		Message: message,
	}
}

// Wrap creates an Error that wraps an underlying error for errors.Is/As chains.
func Wrap(code int, reason string, err error) *Error {
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	return &Error{
		Code:    int32(code),
		Reason:  reason,
		Message: msg,
		cause:   err,
	}
}

// --- Status helpers ---

func BadRequest(reason, message string) *Error {
	return New(400, reason, message)
}

// Unauthorized provides functionality for Unauthorized.
func Unauthorized(reason, message string) *Error {
	return New(401, reason, message)
}

// Forbidden provides functionality for Forbidden.
func Forbidden(reason, message string) *Error {
	return New(403, reason, message)
}

// NotFound provides functionality for NotFound.
func NotFound(reason, message string) *Error {
	return New(404, reason, message)
}

// Conflict provides functionality for Conflict.
func Conflict(reason, message string) *Error {
	return New(409, reason, message)
}

// Internal provides functionality for Internal.
func Internal(reason, message string) *Error {
	return New(500, reason, message)
}

// ServiceUnavailable provides functionality for ServiceUnavailable.
func ServiceUnavailable(reason, message string) *Error {
	return New(503, reason, message)
}

// --- Conversion ---
// Error implements the Error method.

// New creates a new instance.

// BadRequest provides functionality for BadRequest.

// Unauthorized provides functionality for Unauthorized.

// Forbidden provides functionality for Forbidden.

// NotFound provides functionality for NotFound.

// Conflict provides functionality for Conflict.

// Internal provides functionality for Internal.

// ServiceUnavailable provides functionality for ServiceUnavailable.

// FromError provides functionality for FromError.
func FromError(err error) *Error {
	if err == nil {
		return nil
	}
	var se *Error
	if stderrors.As(err, &se) {
		return se
	}
	return &Error{
		Code:    500,
		Reason:  "INTERNAL_SERVER_ERROR",
		Message: err.Error(),
		cause:   err,
	}
}

// Is provides functionality for Is.
func Is(err error, target error) bool {
	return stderrors.Is(err, target)
}
