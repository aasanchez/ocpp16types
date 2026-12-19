package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = CertificateSignedStatusEnumType("")

// CertificateSignedStatusEnumType is the enumeration
// CertificateSignedStatusEnumType of the Security Whitepaper.
//
// Section 6.2: "CertificateSignedStatusEnumType is used by:
// CertificateSigned.conf"
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 6.2
// CertificateSignedStatusEnumType.
type CertificateSignedStatusEnumType string

// [CertificateSignedStatusEnumType] values, as defined in the Security
// Whitepaper, section 6.2.
const (
	// CertificateSignedStatusEnumTypeAccepted is "Accepted": "Signed
	// certificate is valid."
	CertificateSignedStatusEnumTypeAccepted CertificateSignedStatusEnumType = "Accepted"
	// CertificateSignedStatusEnumTypeRejected is "Rejected": "Signed
	// certificate is invalid."
	CertificateSignedStatusEnumTypeRejected CertificateSignedStatusEnumType = "Rejected"
)

// IsValid reports whether the value is one of the
// [CertificateSignedStatusEnumType] values in the Security Whitepaper, section
// 6.2.
func (c CertificateSignedStatusEnumType) IsValid() bool {
	switch c {
	case CertificateSignedStatusEnumTypeAccepted,
		CertificateSignedStatusEnumTypeRejected:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c CertificateSignedStatusEnumType) String() string {
	return string(c)
}

// ParseCertificateSignedStatusEnumType returns the
// [CertificateSignedStatusEnumType] whose value is exactly input, as spelled in
// the Security Whitepaper, section 6.2. The match is case-sensitive and input
// is not trimmed. For example, ParseCertificateSignedStatusEnumType("Accepted")
// returns CertificateSignedStatusEnumTypeAccepted, but
// ParseCertificateSignedStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     CertificateSignedStatusEnumType values of section 6.2.
//
// The Section of the error is "Security 6.2".
func ParseCertificateSignedStatusEnumType(
	input string,
) (CertificateSignedStatusEnumType, error) {
	return parseEnum[CertificateSignedStatusEnumType](
		input,
		"CertificateSignedStatusEnumType",
		securitySection+"6.2",
	)
}
