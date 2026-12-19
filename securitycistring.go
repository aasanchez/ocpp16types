package ocpp16types

import "fmt"

// Compile-time interface verification.
var (
	_ fmt.Stringer = (*CiString40Type)(nil)
	_ fmt.Stringer = (*CiString128Type)(nil)
)

// Maximum lengths of the CiString types of the Security Whitepaper, in
// characters. Each value is the number in the type name (sections 6.5 and
// 6.6). The whitepaper changelog (section 9) writes the serialNumber of
// CertificateHashDataType as "string[0..40]", so the length is a maximum.
const (
	ciString40Max  = 40
	ciString128Max = 128
)

// Spec text of the CiString types of the Security Whitepaper.
const (
	ciString40Rule  = "Generic case insensitive string of 40 characters."
	ciString128Rule = "Generic case insensitive string of 128 characters."
)

// Security Whitepaper sections that define the CiString types.
const (
	ciString40Section  = securitySection + "6.5"
	ciString128Section = securitySection + "6.6"
)

// CiString40Type is a "Generic case insensitive string of 40 characters."
// (Security Whitepaper section 6.5), of field type CiString[40]: "String is
// case insensitive." The length is a maximum, not a required length, as for
// the OCPP 1.6 CiString types (errata v4.0 items 3.58 to 3.62), so an empty
// value is valid. Section 2.2 of OCPP 1.6 defines CiString as "Case
// Insensitive String. Only printable ASCII allowed", so every character
// must be in the range 32 to 126.
//
// CertificateHashDataType (section 6.1) uses it for serialNumber.
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 6.5
// CiString40Type; OCPP 1.6 Edition 2, section 2.2
// Definitions.
type CiString40Type struct {
	value ciString
}

// NewCiString40Type creates a new [CiString40Type] from a string value. The
// value can be empty.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The rules:
//   - At most 40 characters (Security Whitepaper section 6.5).
//   - Only printable ASCII, characters 32 to 126 (OCPP 1.6 section 2.2).
func NewCiString40Type(value string) (CiString40Type, error) {
	text, err := newCiStringWithRule(
		value,
		ciString40Max,
		"CiString40Type",
		ciString40LengthRule,
		ciString40Section,
	)

	return CiString40Type{value: text}, err
}

// Value returns the underlying string value of the [CiString40Type].
func (c CiString40Type) Value() string {
	return c.value.val()
}

// String implements the [fmt.Stringer] interface, returning the string value.
func (c CiString40Type) String() string {
	return c.value.val()
}

// Equal reports whether c and other are the same [CiString40Type], ignoring
// case. Section 6.5 says "String is case insensitive", so "fff" and "FFF"
// are equal. Value and String keep the case as received. The == operator
// compares case-sensitively; use Equal to compare as the spec does.
func (c CiString40Type) Equal(other CiString40Type) bool {
	return c.value.equal(other.value)
}

// CiString128Type is a "Generic case insensitive string of 128
// characters." (Security Whitepaper section 6.6), of field type
// CiString[128]: "String is case insensitive." The length is a maximum, not
// a required length, as for the OCPP 1.6 CiString types (errata v4.0 items
// 3.58 to 3.62), so an empty value is valid. Section 2.2 of OCPP 1.6
// defines CiString as "Case Insensitive String. Only printable ASCII
// allowed", so every character must be in the range 32 to 126.
//
// CertificateHashDataType (section 6.1) uses it for issuerNameHash and
// issuerKeyHash.
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 6.6
// CiString128Type; OCPP 1.6 Edition 2, section 2.2
// Definitions.
type CiString128Type struct {
	value ciString
}

// NewCiString128Type creates a new [CiString128Type] from a string value.
// The value can be empty.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The rules:
//   - At most 128 characters (Security Whitepaper section 6.6).
//   - Only printable ASCII, characters 32 to 126 (OCPP 1.6 section 2.2).
func NewCiString128Type(value string) (CiString128Type, error) {
	text, err := newCiStringWithRule(
		value,
		ciString128Max,
		"CiString128Type",
		ciString128LengthRule,
		ciString128Section,
	)

	return CiString128Type{value: text}, err
}

// Value returns the underlying string value of the [CiString128Type].
func (c CiString128Type) Value() string {
	return c.value.val()
}

// String implements the [fmt.Stringer] interface, returning the string value.
func (c CiString128Type) String() string {
	return c.value.val()
}

// Equal reports whether c and other are the same [CiString128Type],
// ignoring case. Section 6.6 says "String is case insensitive", so a hash
// in lower-case hexadecimal equals the same hash in upper case. Value and
// String keep the case as received. The == operator compares
// case-sensitively; use Equal to compare as the spec does.
func (c CiString128Type) Equal(other CiString128Type) bool {
	return c.value.equal(other.value)
}

// ciString40LengthRule returns the length rule of [CiString40Type].
func ciString40LengthRule() string {
	return ciString40Rule
}

// ciString128LengthRule returns the length rule of [CiString128Type].
func ciString128LengthRule() string {
	return ciString128Rule
}
