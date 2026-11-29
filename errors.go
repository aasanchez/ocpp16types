package ocpp16types

import (
	"errors"
)

// errorFieldFormat wraps an error with the name of the field that caused
// it. The first parameter is the field name and the second is the wrapped
// error, so errors.Is and errors.As still work.
const errorFieldFormat = "%s: %w"

var (
	// ErrEmptyValue is a sentinel error for empty field validation.
	ErrEmptyValue = errors.New("value cannot be empty")

	// ErrInvalidValue is a sentinel error for invalid field validation.
	ErrInvalidValue = errors.New("invalid value")
)
