// Package apperr separates business errors, which the sender has to fix, from
// technical ones, which are worth retrying. Anything that is not an *Error is technical.
package apperr

import "errors"

type Kind int

const (
	Invalid Kind = iota + 1
	NotFound
	Conflict
)

type Error struct {
	Kind    Kind
	Message string
}

func (e *Error) Error() string { return e.Message }

func New(kind Kind, message string) error {
	return &Error{Kind: kind, Message: message}
}

// As returns the business error in err's chain, or nil for a technical error.
func As(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return e
	}

	return nil
}
