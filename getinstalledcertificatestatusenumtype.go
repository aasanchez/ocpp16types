package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = GetInstalledCertificateStatusEnumType("")

// GetInstalledCertificateStatusEnumType is the enumeration
// GetInstalledCertificateStatusEnumType of the Security Whitepaper.
//
// Section 6.11: "GetInstalledCertificateStatusEnumType is used by:
// GetInstalledCertificateIds.conf"
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 6.11
// GetInstalledCertificateStatusEnumType.
type GetInstalledCertificateStatusEnumType string

// [GetInstalledCertificateStatusEnumType] values, as defined in the Security
// Whitepaper, section 6.11.
const (
	// GetInstalledCertificateStatusEnumTypeAccepted is "Accepted": "Normal
	// successful completion (no errors)."
	GetInstalledCertificateStatusEnumTypeAccepted GetInstalledCertificateStatusEnumType = "Accepted"
	// GetInstalledCertificateStatusEnumTypeNotFound is "NotFound": "Requested
	// certificate not found."
	GetInstalledCertificateStatusEnumTypeNotFound GetInstalledCertificateStatusEnumType = "NotFound"
)

// IsValid reports whether the value is one of the
// [GetInstalledCertificateStatusEnumType] values in the Security Whitepaper,
// section 6.11.
func (g GetInstalledCertificateStatusEnumType) IsValid() bool {
	switch g {
	case GetInstalledCertificateStatusEnumTypeAccepted,
		GetInstalledCertificateStatusEnumTypeNotFound:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (g GetInstalledCertificateStatusEnumType) String() string {
	return string(g)
}

// ParseGetInstalledCertificateStatusEnumType returns the
// [GetInstalledCertificateStatusEnumType] whose value is exactly input, as
// spelled in the Security Whitepaper, section 6.11. The match is case-sensitive
// and input is not trimmed. For example,
// ParseGetInstalledCertificateStatusEnumType("Accepted") returns
// GetInstalledCertificateStatusEnumTypeAccepted, but
// ParseGetInstalledCertificateStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     GetInstalledCertificateStatusEnumType values of section 6.11.
//
// The Section of the error is "Security 6.11".
func ParseGetInstalledCertificateStatusEnumType(
	input string,
) (GetInstalledCertificateStatusEnumType, error) {
	return parseEnum[GetInstalledCertificateStatusEnumType](
		input,
		"GetInstalledCertificateStatusEnumType",
		securitySection+"6.11",
	)
}
