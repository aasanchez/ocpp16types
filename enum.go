package ocpp16types

import "fmt"

// enumeration is the set of OCPP 1.6 enumeration types in this package.
// Each one is a string type with an IsValid method that reports whether the
// value is one of the spellings in its section of chapter 7.
type enumeration interface {
	~string
	IsValid() bool
}

// parseEnum converts input to the enumeration type T. It accepts input only
// if it is exactly one of the values of T: the match is case-sensitive and
// input is not trimmed. typeName and section name the type and its section
// of OCPP 1.6 Edition 2 in the error message.
func parseEnum[T enumeration](input, typeName, section string) (T, error) {
	value := T(input)
	if !value.IsValid() {
		return "", fmt.Errorf(
			"%s: %w: %q is not a valid %s "+
				"(OCPP 1.6 Edition 2, section %s)",
			"Parse"+typeName,
			ErrInvalidValue,
			input,
			typeName,
			section,
		)
	}

	return value, nil
}
