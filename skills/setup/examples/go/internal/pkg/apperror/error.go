package apperror

import "runtime"

type Kind int

const (
	Internal Kind = iota // no status of its own: 500, or 504 for a deadline
	Invalid
	NotFound
	Conflict
	Forbidden
	Unavailable
)

type Error struct {
	Kind    Kind
	Code    string
	Message string
	cause   error
	stack   []uintptr
}

func Fail(kind Kind, code, message string) error { return newError(kind, code, message, nil) }

func Wrap(kind Kind, code, message string, cause error) error {
	return newError(kind, code, message, cause)
}

func newError(kind Kind, code, message string, cause error) *Error {
	pcs := make([]uintptr, 32)
	n := runtime.Callers(3, pcs) // skip Callers, newError and Fail or Wrap
	return &Error{Kind: kind, Code: code, Message: message, cause: cause, stack: pcs[:n]}
}

func (e *Error) Error() string {
	if e.cause == nil {
		return e.Code
	}
	return e.Code + ": " + e.cause.Error()
}

func (e *Error) Unwrap() error { return e.cause }

func (e *Error) Stack() []uintptr { return e.stack }
