package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = GenericStatusEnumType("")

// GenericStatusEnumType is the enumeration GenericStatusEnumType of the
// Security Whitepaper: "Generic message response status"
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 6.10
// GenericStatusEnumType.
type GenericStatusEnumType string

// [GenericStatusEnumType] values, as defined in the Security Whitepaper,
// section 6.10.
const (
	// GenericStatusEnumTypeAccepted is "Accepted": "Request has been accepted
	// and will be executed."
	GenericStatusEnumTypeAccepted GenericStatusEnumType = "Accepted"
	// GenericStatusEnumTypeRejected is "Rejected": "Request has not been
	// accepted and will not be executed."
	GenericStatusEnumTypeRejected GenericStatusEnumType = "Rejected"
)

// IsValid reports whether the value is one of the [GenericStatusEnumType]
// values in the Security Whitepaper, section 6.10.
func (g GenericStatusEnumType) IsValid() bool {
	switch g {
	case GenericStatusEnumTypeAccepted,
		GenericStatusEnumTypeRejected:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (g GenericStatusEnumType) String() string {
	return string(g)
}

// ParseGenericStatusEnumType returns the [GenericStatusEnumType] whose value is
// exactly input, as spelled in the Security Whitepaper, section 6.10. The match
// is case-sensitive and input is not trimmed. For example,
// ParseGenericStatusEnumType("Accepted") returns GenericStatusEnumTypeAccepted,
// but ParseGenericStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     GenericStatusEnumType values of section 6.10.
//
// The Section of the error is "Security 6.10".
func ParseGenericStatusEnumType(input string) (GenericStatusEnumType, error) {
	return parseEnum[GenericStatusEnumType](
		input,
		"GenericStatusEnumType",
		securitySection+"6.10",
	)
}
