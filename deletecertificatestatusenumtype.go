package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = DeleteCertificateStatusEnumType("")

// DeleteCertificateStatusEnumType is the enumeration
// DeleteCertificateStatusEnumType of the Security Whitepaper.
//
// Section 6.7: "DeleteCertificateStatusEnumType is used by:
// DeleteCertificate.conf"
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 6.7
// DeleteCertificateStatusEnumType.
type DeleteCertificateStatusEnumType string

// [DeleteCertificateStatusEnumType] values, as defined in the Security
// Whitepaper, section 6.7.
const (
	// DeleteCertificateStatusEnumTypeAccepted is "Accepted": "Normal successful
	// completion (no errors)."
	DeleteCertificateStatusEnumTypeAccepted DeleteCertificateStatusEnumType = "Accepted"
	// DeleteCertificateStatusEnumTypeFailed is "Failed": "Processing failure."
	DeleteCertificateStatusEnumTypeFailed DeleteCertificateStatusEnumType = "Failed"
	// DeleteCertificateStatusEnumTypeNotFound is "NotFound": "Requested
	// resource not found."
	DeleteCertificateStatusEnumTypeNotFound DeleteCertificateStatusEnumType = "NotFound"
)

// IsValid reports whether the value is one of the
// [DeleteCertificateStatusEnumType] values in the Security Whitepaper, section
// 6.7.
func (d DeleteCertificateStatusEnumType) IsValid() bool {
	switch d {
	case DeleteCertificateStatusEnumTypeAccepted,
		DeleteCertificateStatusEnumTypeFailed,
		DeleteCertificateStatusEnumTypeNotFound:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (d DeleteCertificateStatusEnumType) String() string {
	return string(d)
}

// ParseDeleteCertificateStatusEnumType returns the
// [DeleteCertificateStatusEnumType] whose value is exactly input, as spelled in
// the Security Whitepaper, section 6.7. The match is case-sensitive and input
// is not trimmed. For example, ParseDeleteCertificateStatusEnumType("Accepted")
// returns DeleteCertificateStatusEnumTypeAccepted, but
// ParseDeleteCertificateStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     DeleteCertificateStatusEnumType values of section 6.7.
//
// The Section of the error is "Security 6.7".
func ParseDeleteCertificateStatusEnumType(
	input string,
) (DeleteCertificateStatusEnumType, error) {
	return parseEnum[DeleteCertificateStatusEnumType](
		input,
		"DeleteCertificateStatusEnumType",
		securitySection+"6.7",
	)
}
