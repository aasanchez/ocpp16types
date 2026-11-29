package ocpp16types

// enumValue is an OCPP enumeration type (chapter 7): a string type with an
// IsValid method.
type enumValue interface {
	~string
	IsValid() bool
}

// requiredEnum checks a required enumeration field of a class. It returns a
// *ValidationError that wraps ErrEmptyValue when the field is empty, as in
// the zero value of the class. It returns a *ValidationError that wraps
// ErrInvalidValue when the field holds a string that is not a value of the
// enumeration. It returns nil when the field holds a value of the
// enumeration.
//
// The rule and section are those of the class field, for example
// "Required" and "7.27" for status of IdTagInfo. enumSection is the section
// of the enumeration, for example "7.2" for AuthorizationStatus.
func requiredEnum[E enumValue](
	field, ocppType string,
	value E,
	rule, section, enumSection string,
) error {
	if value == "" {
		return emptyValue(field, ocppType, rule, section)
	}

	if !value.IsValid() {
		return invalidEnum(field, ocppType, string(value), enumSection)
	}

	return nil
}
