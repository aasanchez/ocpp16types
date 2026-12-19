package ocpp16types

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Compile-time interface verification.
var (
	_ fmt.Stringer = (*CiString20Type)(nil)
	_ fmt.Stringer = (*CiString25Type)(nil)
	_ fmt.Stringer = (*CiString50Type)(nil)
	_ fmt.Stringer = (*CiString255Type)(nil)
	_ fmt.Stringer = (*CiString500Type)(nil)
)

// Maximum lengths of the OCPP 1.6 CiString types, in characters. Each
// value is the number in the type name (sections 7.15 to 7.19). Errata v4.0
// items 3.58 to 3.62 state that it is "a maximum length, not a required
// length".
const (
	ciString20Max  = 20
	ciString25Max  = 25
	ciString50Max  = 50
	ciString255Max = 255
	ciString500Max = 500
)

// ciString is the internal implementation of OCPP 1.6 case-insensitive string
// validation. It validates string length and ensures only printable ASCII
// characters (32-126) are present.
type ciString struct {
	value string
}

// newCiString creates a new ciString with the given maximum length
// constraint. ciStringType is the spec name of the type, for example
// "CiString20Type", and section is the section that defines it. It returns
// a [*ValidationError] for each rule the input breaks: longer than maxLen,
// non-printable ASCII characters, or both (joined with [errors.Join]). An
// empty input is valid: errata 3.58 to 3.62 define each CiString length as
// "a maximum length, not a required length".
func newCiString(
	input string,
	maxLen int,
	ciStringType string,
	section string,
) (ciString, error) {
	return newCiStringWithRule(
		input,
		maxLen,
		ciStringType,
		func() string {
			return "A case insensitive string with a maximum length of " +
				strconv.Itoa(maxLen) + " characters. [errata v4.0 item " +
				ciStringErratum(section) + "]"
		},
		section,
	)
}

// newCiStringWithRule is newCiString with the text of the length rule
// given by the caller, for a CiString type whose length rule is not in
// errata v4.0, such as the Security Whitepaper types. lengthRule is called
// only when the input is too long, so a valid input does not build the
// error text.
func newCiStringWithRule(
	input string,
	maxLen int,
	ciStringType string,
	lengthRule func() string,
	section string,
) (ciString, error) {
	var errs []error

	// The spec counts the length in characters, not bytes. The two differ
	// only for non-ASCII input, which the printable ASCII rule rejects, but
	// counting characters keeps the length rule correct on its own.
	if utf8.RuneCountInString(input) > maxLen {
		errs = append(errs, invalidValue(
			"",
			ciStringType,
			input,
			lengthRule(),
			section,
		))
	}

	if !isPrintableASCII(input) {
		errs = append(errs, invalidValue(
			"",
			ciStringType,
			input,
			printableASCIIRule,
			printableASCIISection,
		))
	}

	if len(errs) > errCountZero {
		return ciString{}, errors.Join(errs...)
	}

	return ciString{value: input}, nil
}

// ciStringErratum returns the errata v4.0 item that defines the length rule
// of the CiString type in section. It returns "" for any other section.
func ciStringErratum(section string) string {
	switch section {
	case "7.15":
		return "3.58"
	case "7.16":
		return "3.59"
	case "7.17":
		return "3.60"
	case "7.18":
		return "3.61"
	case "7.19":
		return "3.62"
	default:
		return ""
	}
}

// val returns the underlying string value.
func (c ciString) val() string {
	return c.value
}

// equal reports whether c and other hold the same value, ignoring case.
// Section 2.2 defines CiString as "Case Insensitive String". The constructors
// accept only printable ASCII, so [strings.EqualFold] folds only the letters
// A-Z and a-z here.
func (c ciString) equal(other ciString) bool {
	return strings.EqualFold(c.value, other.value)
}

// CiString20Type is "A case insensitive string with a maximum length of 20
// characters." (OCPP 1.6 section 7.15, as corrected by errata v4.0 item
// 3.58). The length is a maximum, not a required length, so an empty
// value is valid. Section 2.2 defines CiString as "Case Insensitive String.
// Only printable ASCII allowed", so every character must be in the range 32
// to 126.
//
// Spec: OCPP 1.6 Edition 2, section 7.15 CiString20Type, as corrected by
// errata v4.0 item 3.58; section 2.2 Definitions.
type CiString20Type struct {
	value ciString
}

// NewCiString20Type creates a new [CiString20Type] from a string value. The
// value can be empty.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The rules:
//   - At most 20 characters (section 7.15, errata v4.0 item 3.58).
//   - Only printable ASCII, characters 32 to 126 (section 2.2).
func NewCiString20Type(value string) (CiString20Type, error) {
	cs, err := newCiString(value, ciString20Max, "CiString20Type", "7.15")

	return CiString20Type{value: cs}, err
}

// Value returns the underlying string value of the [CiString20Type].
func (c CiString20Type) Value() string {
	return c.value.val()
}

// String implements the [fmt.Stringer] interface, returning the string value.
func (c CiString20Type) String() string {
	return c.value.val()
}

// Equal reports whether c and other are the same [CiString20Type], ignoring
// case. A CiString is a "Case Insensitive String" (section 2.2) and section
// 7.15 defines CiString20Type as "a case insensitive string", so "abc"
// and "ABC" are equal. Value and String keep the case as received. The ==
// operator compares case-sensitively; use Equal to compare as the spec does.
// A map key compares the same way as ==, so for a key that ignores case use
// strings.ToLower(c.String()).
func (c CiString20Type) Equal(other CiString20Type) bool {
	return c.value.equal(other.value)
}

// CiString25Type is "A case insensitive string with a maximum length of 25
// characters." (OCPP 1.6 section 7.16, as corrected by errata v4.0 item
// 3.59). The length is a maximum, not a required length, so an empty
// value is valid. Section 2.2 defines CiString as "Case Insensitive String.
// Only printable ASCII allowed", so every character must be in the range 32
// to 126.
//
// Spec: OCPP 1.6 Edition 2, section 7.16 CiString25Type, as corrected by
// errata v4.0 item 3.59; section 2.2 Definitions.
type CiString25Type struct {
	value ciString
}

// NewCiString25Type creates a new [CiString25Type] from a string value. The
// value can be empty.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The rules:
//   - At most 25 characters (section 7.16, errata v4.0 item 3.59).
//   - Only printable ASCII, characters 32 to 126 (section 2.2).
func NewCiString25Type(value string) (CiString25Type, error) {
	cs, err := newCiString(value, ciString25Max, "CiString25Type", "7.16")

	return CiString25Type{value: cs}, err
}

// Value returns the underlying string value of the [CiString25Type].
func (c CiString25Type) Value() string {
	return c.value.val()
}

// String implements the [fmt.Stringer] interface, returning the string value.
func (c CiString25Type) String() string {
	return c.value.val()
}

// Equal reports whether c and other are the same [CiString25Type], ignoring
// case. A CiString is a "Case Insensitive String" (section 2.2) and section
// 7.16 defines CiString25Type as "a case insensitive string", so "abc"
// and "ABC" are equal. Value and String keep the case as received. The ==
// operator compares case-sensitively; use Equal to compare as the spec does.
// A map key compares the same way as ==, so for a key that ignores case use
// strings.ToLower(c.String()).
func (c CiString25Type) Equal(other CiString25Type) bool {
	return c.value.equal(other.value)
}

// CiString50Type is "A case insensitive string with a maximum length of 50
// characters." (OCPP 1.6 section 7.17, as corrected by errata v4.0 item
// 3.60). The length is a maximum, not a required length, so an empty
// value is valid. Section 2.2 defines CiString as "Case Insensitive String.
// Only printable ASCII allowed", so every character must be in the range 32
// to 126.
//
// Spec: OCPP 1.6 Edition 2, section 7.17 CiString50Type, as corrected by
// errata v4.0 item 3.60; section 2.2 Definitions.
type CiString50Type struct {
	value ciString
}

// NewCiString50Type creates a new [CiString50Type] from a string value. The
// value can be empty.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The rules:
//   - At most 50 characters (section 7.17, errata v4.0 item 3.60).
//   - Only printable ASCII, characters 32 to 126 (section 2.2).
func NewCiString50Type(value string) (CiString50Type, error) {
	cs, err := newCiString(value, ciString50Max, "CiString50Type", "7.17")

	return CiString50Type{value: cs}, err
}

// Value returns the underlying string value of the [CiString50Type].
func (c CiString50Type) Value() string {
	return c.value.val()
}

// String implements the [fmt.Stringer] interface, returning the string value.
func (c CiString50Type) String() string {
	return c.value.val()
}

// Equal reports whether c and other are the same [CiString50Type], ignoring
// case. A CiString is a "Case Insensitive String" (section 2.2) and section
// 7.17 defines CiString50Type as "a case insensitive string", so "abc"
// and "ABC" are equal. Value and String keep the case as received. The ==
// operator compares case-sensitively; use Equal to compare as the spec does.
// A map key compares the same way as ==, so for a key that ignores case use
// strings.ToLower(c.String()).
func (c CiString50Type) Equal(other CiString50Type) bool {
	return c.value.equal(other.value)
}

// CiString255Type is "A case insensitive string with a maximum length of 255
// characters." (OCPP 1.6 section 7.18, as corrected by errata v4.0 item
// 3.61). The length is a maximum, not a required length, so an empty
// value is valid. Section 2.2 defines CiString as "Case Insensitive String.
// Only printable ASCII allowed", so every character must be in the range 32
// to 126.
//
// Spec: OCPP 1.6 Edition 2, section 7.18 CiString255Type, as corrected by
// errata v4.0 item 3.61; section 2.2 Definitions.
type CiString255Type struct {
	value ciString
}

// NewCiString255Type creates a new [CiString255Type] from a string value. The
// value can be empty.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The rules:
//   - At most 255 characters (section 7.18, errata v4.0 item 3.61).
//   - Only printable ASCII, characters 32 to 126 (section 2.2).
func NewCiString255Type(value string) (CiString255Type, error) {
	cs, err := newCiString(value, ciString255Max, "CiString255Type", "7.18")

	return CiString255Type{value: cs}, err
}

// Value returns the underlying string value of the [CiString255Type].
func (c CiString255Type) Value() string {
	return c.value.val()
}

// String implements the [fmt.Stringer] interface, returning the string value.
func (c CiString255Type) String() string {
	return c.value.val()
}

// Equal reports whether c and other are the same [CiString255Type], ignoring
// case. A CiString is a "Case Insensitive String" (section 2.2) and section
// 7.18 defines CiString255Type as "a case insensitive string", so "abc"
// and "ABC" are equal. Value and String keep the case as received. The ==
// operator compares case-sensitively; use Equal to compare as the spec does.
// A map key compares the same way as ==, so for a key that ignores case use
// strings.ToLower(c.String()).
func (c CiString255Type) Equal(other CiString255Type) bool {
	return c.value.equal(other.value)
}

// CiString500Type is "A case insensitive string with a maximum length of 500
// characters." (OCPP 1.6 section 7.19, as corrected by errata v4.0 item
// 3.62). The length is a maximum, not a required length, so an empty
// value is valid. Section 2.2 defines CiString as "Case Insensitive String.
// Only printable ASCII allowed", so every character must be in the range 32
// to 126.
//
// Spec: OCPP 1.6 Edition 2, section 7.19 CiString500Type, as corrected by
// errata v4.0 item 3.62; section 2.2 Definitions.
type CiString500Type struct {
	value ciString
}

// NewCiString500Type creates a new [CiString500Type] from a string value. The
// value can be empty.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The rules:
//   - At most 500 characters (section 7.19, errata v4.0 item 3.62).
//   - Only printable ASCII, characters 32 to 126 (section 2.2).
func NewCiString500Type(value string) (CiString500Type, error) {
	cis, err := newCiString(value, ciString500Max, "CiString500Type", "7.19")

	return CiString500Type{value: cis}, err
}

// Value returns the underlying string value of the [CiString500Type].
func (c CiString500Type) Value() string {
	return c.value.val()
}

// String implements the [fmt.Stringer] interface, returning the string value.
func (c CiString500Type) String() string {
	return c.value.val()
}

// Equal reports whether c and other are the same [CiString500Type], ignoring
// case. A CiString is a "Case Insensitive String" (section 2.2) and section
// 7.19 defines CiString500Type as "a case insensitive string", so "abc"
// and "ABC" are equal. Value and String keep the case as received. The ==
// operator compares case-sensitively; use Equal to compare as the spec does.
// A map key compares the same way as ==, so for a key that ignores case use
// strings.ToLower(c.String()).
func (c CiString500Type) Equal(other CiString500Type) bool {
	return c.value.equal(other.value)
}
