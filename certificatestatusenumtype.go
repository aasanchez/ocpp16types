package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = CertificateStatusEnumType("")

// CertificateStatusEnumType is the enumeration CertificateStatusEnumType of the
// Security Whitepaper: "Status of the certificate."
//
// Section 6.3: "CertificateStatusEnumType is used by: InstallCertificate.conf"
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 6.3
// CertificateStatusEnumType.
type CertificateStatusEnumType string

// [CertificateStatusEnumType] values, as defined in the Security Whitepaper,
// section 6.3.
const (
	// CertificateStatusEnumTypeAccepted is "Accepted": "The installation of the
	// certificate succeeded."
	CertificateStatusEnumTypeAccepted CertificateStatusEnumType = "Accepted"
	// CertificateStatusEnumTypeFailed is "Failed": "The certificate is valid
	// and correct, but there is another reason the installation did not
	// succeed."
	CertificateStatusEnumTypeFailed CertificateStatusEnumType = "Failed"
	// CertificateStatusEnumTypeRejected is "Rejected": "The certificate is
	// invalid and/or incorrect OR the CPO tries to install more certificates
	// than allowed."
	CertificateStatusEnumTypeRejected CertificateStatusEnumType = "Rejected"
)

// IsValid reports whether the value is one of the [CertificateStatusEnumType]
// values in the Security Whitepaper, section 6.3.
func (c CertificateStatusEnumType) IsValid() bool {
	switch c {
	case CertificateStatusEnumTypeAccepted,
		CertificateStatusEnumTypeFailed,
		CertificateStatusEnumTypeRejected:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c CertificateStatusEnumType) String() string {
	return string(c)
}

// ParseCertificateStatusEnumType returns the [CertificateStatusEnumType] whose
// value is exactly input, as spelled in the Security Whitepaper, section 6.3.
// The match is case-sensitive and input is not trimmed. For example,
// ParseCertificateStatusEnumType("Accepted") returns
// CertificateStatusEnumTypeAccepted, but
// ParseCertificateStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     CertificateStatusEnumType values of section 6.3.
//
// The Section of the error is "Security 6.3".
func ParseCertificateStatusEnumType(
	input string,
) (CertificateStatusEnumType, error) {
	return parseEnum[CertificateStatusEnumType](
		input,
		"CertificateStatusEnumType",
		securitySection+"6.3",
	)
}
