package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ValueFormat("")

// ValueFormat is the OCPP 1.6 enumeration ValueFormat: "Format that specifies
// how the value element in SampledValue is to be interpreted."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.49 ValueFormat.
type ValueFormat string

// Alias for shorter constant names within this package.
type vf = ValueFormat

// ValueFormat values, as defined in OCPP 1.6 Edition 2, section 7.49.
const (
	// ValueFormatRaw is "Raw": "Data is to be interpreted as
	// integer/decimal numeric data."
	ValueFormatRaw vf = "Raw"
	// ValueFormatSignedData is "SignedData": "Data is represented as a
	// signed binary data block, encoded as hex data."
	ValueFormatSignedData vf = "SignedData"
)

// IsValid reports whether the value is one of the ValueFormat values in OCPP
// 1.6 Edition 2, section 7.49.
func (v ValueFormat) IsValid() bool {
	switch v {
	case ValueFormatRaw, ValueFormatSignedData:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (v ValueFormat) String() string {
	return string(v)
}

// ParseValueFormat returns the ValueFormat whose value is exactly input, as
// spelled in OCPP 1.6 Edition 2, section 7.49. The match is case-sensitive and
// input is not trimmed. For example, ParseValueFormat("Raw") returns
// ValueFormatRaw, but ParseValueFormat("raw") returns an error.
//
// ParseValueFormat returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the ValueFormat values. This includes an empty input.
func ParseValueFormat(input string) (ValueFormat, error) {
	return parseEnum[ValueFormat](input, "ValueFormat", "7.49")
}
