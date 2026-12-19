package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = HashAlgorithmEnumType("")

// HashAlgorithmEnumType is the enumeration HashAlgorithmEnumType of the
// Security Whitepaper.
//
// Section 6.12: "HashAlgorithmEnumType is used by: CertificateHashDataType"
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 6.12
// HashAlgorithmEnumType.
type HashAlgorithmEnumType string

// [HashAlgorithmEnumType] values, as defined in the Security Whitepaper,
// section 6.12.
const (
	// HashAlgorithmEnumTypeSHA256 is "SHA256": "SHA-256 hash algorithm."
	HashAlgorithmEnumTypeSHA256 HashAlgorithmEnumType = "SHA256"
	// HashAlgorithmEnumTypeSHA384 is "SHA384": "SHA-384 hash algorithm."
	HashAlgorithmEnumTypeSHA384 HashAlgorithmEnumType = "SHA384"
	// HashAlgorithmEnumTypeSHA512 is "SHA512": "SHA-512 hash algorithm."
	HashAlgorithmEnumTypeSHA512 HashAlgorithmEnumType = "SHA512"
)

// IsValid reports whether the value is one of the [HashAlgorithmEnumType]
// values in the Security Whitepaper, section 6.12.
func (h HashAlgorithmEnumType) IsValid() bool {
	switch h {
	case HashAlgorithmEnumTypeSHA256,
		HashAlgorithmEnumTypeSHA384,
		HashAlgorithmEnumTypeSHA512:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (h HashAlgorithmEnumType) String() string {
	return string(h)
}

// ParseHashAlgorithmEnumType returns the [HashAlgorithmEnumType] whose value is
// exactly input, as spelled in the Security Whitepaper, section 6.12. The match
// is case-sensitive and input is not trimmed. For example,
// ParseHashAlgorithmEnumType("SHA256") returns HashAlgorithmEnumTypeSHA256, but
// ParseHashAlgorithmEnumType("sha256") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     HashAlgorithmEnumType values of section 6.12.
//
// The Section of the error is "Security 6.12".
func ParseHashAlgorithmEnumType(input string) (HashAlgorithmEnumType, error) {
	return parseEnum[HashAlgorithmEnumType](
		input,
		"HashAlgorithmEnumType",
		securitySection+"6.12",
	)
}
