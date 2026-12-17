package apperr

import "errors"

type Code string

const (
	CodeInvalid                Code = "invalid"
	CodeUnauthenticated        Code = "unauthenticated"
	CodeForbidden              Code = "forbidden"
	CodeNotFound               Code = "not_found"
	CodeConflict               Code = "conflict"
	CodeRateLimited            Code = "rate_limited"
	CodePasswordChangeRequired Code = "password_change_required"
)

// Error is a failure the caller can act on. Message is German and shown to users as-is.
type Error struct {
	Code    Code
	Message string
}

func (e *Error) Error() string { return string(e.Code) + ": " + e.Message }

func New(code Code, message string) error { return &Error{Code: code, Message: message} }

func Invalid(message string) error   { return New(CodeInvalid, message) }
func Forbidden(message string) error { return New(CodeForbidden, message) }
func NotFound(message string) error  { return New(CodeNotFound, message) }
func Conflict(message string) error  { return New(CodeConflict, message) }

func Unauthenticated() error {
	return New(CodeUnauthenticated, "Bitte melde dich an.")
}

func As(err error) (*Error, bool) {
	var e *Error
	ok := errors.As(err, &e)
	return e, ok
}
