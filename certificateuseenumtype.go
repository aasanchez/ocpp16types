package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = CertificateUseEnumType("")

// CertificateUseEnumType is the enumeration CertificateUseEnumType of the
// Security Whitepaper.
//
// Section 6.4: "CertificateUseEnumType is used by:
// GetInstalledCertificateIds.req, InstallCertificate.req"
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 6.4
// CertificateUseEnumType.
type CertificateUseEnumType string

// [CertificateUseEnumType] values, as defined in the Security Whitepaper,
// section 6.4.
const (
	// CertificateUseEnumTypeCentralSystemRootCertificate is
	// "CentralSystemRootCertificate": "Root certificate, used by the CA to sign
	// the Central System and Charge Point certificate."
	CertificateUseEnumTypeCentralSystemRootCertificate CertificateUseEnumType = "CentralSystemRootCertificate"
	// CertificateUseEnumTypeManufacturerRootCertificate is
	// "ManufacturerRootCertificate": "Root certificate for verification of the
	// Manufacturer certificate."
	CertificateUseEnumTypeManufacturerRootCertificate CertificateUseEnumType = "ManufacturerRootCertificate"
)

// IsValid reports whether the value is one of the [CertificateUseEnumType]
// values in the Security Whitepaper, section 6.4.
func (c CertificateUseEnumType) IsValid() bool {
	switch c {
	case CertificateUseEnumTypeCentralSystemRootCertificate,
		CertificateUseEnumTypeManufacturerRootCertificate:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c CertificateUseEnumType) String() string {
	return string(c)
}

// ParseCertificateUseEnumType returns the [CertificateUseEnumType] whose value
// is exactly input, as spelled in the Security Whitepaper, section 6.4. The
// match is case-sensitive and input is not trimmed. For example,
// ParseCertificateUseEnumType("CentralSystemRootCertificate") returns
// CertificateUseEnumTypeCentralSystemRootCertificate, but
// ParseCertificateUseEnumType("centralsystemrootcertificate") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     CertificateUseEnumType values of section 6.4.
//
// The Section of the error is "Security 6.4".
func ParseCertificateUseEnumType(input string) (CertificateUseEnumType, error) {
	return parseEnum[CertificateUseEnumType](
		input,
		"CertificateUseEnumType",
		securitySection+"6.4",
	)
}
