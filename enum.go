package ocpp16types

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
// of OCPP 1.6 Edition 2. It returns a *ValidationError that wraps
// ErrInvalidValue if input is not a value of T.
func parseEnum[T enumeration](input, typeName, section string) (T, error) {
	value := T(input)
	if !value.IsValid() {
		return "", invalidEnum("", typeName, input, section)
	}

	return value, nil
}

// checkOptionalEnum checks an optional enumeration field of a class. It
// returns nil when value is nil or holds a value of T, and otherwise a
// *ValidationError for field that wraps ErrInvalidValue.
func checkOptionalEnum[T enumeration](
	field string,
	value *T,
	typeName, section string,
) error {
	if value == nil || (*value).IsValid() {
		return nil
	}

	return invalidEnum(field, typeName, string(*value), section)
}
