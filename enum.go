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
// of OCPP 1.6 Edition 2. It returns a [*ValidationError] that wraps
// [ErrEmptyValue] if input is empty, and one that wraps [ErrInvalidValue] if
// input is any other text that is not a value of T.
//
//nolint:ireturn // T is a concrete enumeration type, not an interface.
func parseEnum[T enumeration](input, typeName, section string) (T, error) {
	if input == "" {
		return "", emptyEnum("", typeName, section)
	}

	value := T(input)
	if !value.IsValid() {
		return "", invalidEnum("", typeName, input, section)
	}

	return value, nil
}

// checkOptionalEnum checks an optional enumeration field of a class. It
// returns nil when value is nil or holds a value of T. Otherwise it returns
// a [*ValidationError] for field that wraps [ErrEmptyValue] if value points to
// an empty string, and one that wraps [ErrInvalidValue] if value points to
// any other text that is not a value of T.
func checkOptionalEnum[T enumeration](
	field string,
	value *T,
	typeName, section string,
) error {
	if value == nil || (*value).IsValid() {
		return nil
	}

	if *value == "" {
		return emptyEnum(field, typeName, section)
	}

	return invalidEnum(field, typeName, string(*value), section)
}
