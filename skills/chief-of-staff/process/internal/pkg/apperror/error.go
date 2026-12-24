// Package apperror is the one error type of cos: a code for callers and tests, and a line for the user.
package apperror

import (
	"errors"
	"fmt"
)

type Error struct {
	Code    string
	message string
	cause   error
}

func Fail(code, format string, args ...any) error {
	return &Error{Code: code, message: fmt.Sprintf(format, args...)}
}

func Wrap(cause error, code, format string, args ...any) error {
	return &Error{Code: code, message: fmt.Sprintf(format, args...), cause: cause}
}

func (e *Error) Error() string {
	if e.cause == nil {
		return e.message
	}
	return e.message + ": " + e.cause.Error()
}

func (e *Error) Unwrap() error { return e.cause }

// Has reports whether err, or an error it wraps, carries the code.
func Has(err error, code string) bool {
	for err != nil {
		var found *Error
		if !errors.As(err, &found) {
			return false
		}
		if found.Code == code {
			return true
		}
		err = found.cause
	}
	return false
}
