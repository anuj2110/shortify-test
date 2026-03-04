package apperr

import (
	"fmt"
)

type Error struct {
	Domain  string      // e.g. "urls", "users"
	Kind    Kind        // one of the Kind constants
	Code    string      // stable machine code, e.g. "URL_NOT_FOUND"
	Message string      // client-safe message
	Details interface{} // optional client-safe structured payload
	Err     error       // wrapped underlying cause
}

func (e *Error) Error() string {
	// human-readable for logs; do NOT depend on this string for logic
	if e.Err != nil {
		return fmt.Sprintf("%s:%s:%s: %s: %v", e.Domain, e.Kind, e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s:%s:%s: %s", e.Domain, e.Kind, e.Code, e.Message)
}

func (e *Error) Unwrap() error { return e.Err }

// New is the canonical constructor.
func New(domain string, kind Kind, code, msg string, details interface{}, cause error) *Error {
	return &Error{
		Domain:  domain,
		Kind:    kind,
		Code:    code,
		Message: msg,
		Details: details,
		Err:     cause,
	}
}

// Convenience constructors (optional but ergonomic)
func Validation(domain, code, msg string, details interface{}, cause error) *Error {
	return New(domain, KindValidation, code, msg, details, cause)
}

func NotFound(domain, code, msg string, details interface{}, cause error) *Error {
	return New(domain, KindNotFound, code, msg, details, cause)
}

func Conflict(domain, code, msg string, details interface{}, cause error) *Error {
	return New(domain, KindConflict, code, msg, details, cause)
}

func Unauthorized(domain, code, msg string, details interface{}, cause error) *Error {
	return New(domain, KindUnauthorized, code, msg, details, cause)
}

func Forbidden(domain, code, msg string, details interface{}, cause error) *Error {
	return New(domain, KindForbidden, code, msg, details, cause)
}

func RateLimited(domain, code, msg string, details interface{}, cause error) *Error {
	return New(domain, KindRateLimited, code, msg, details, cause)
}

func Internal(domain, code, msg string, details interface{}, cause error) *Error {
	return New(domain, KindInternal, code, msg, details, cause)
}