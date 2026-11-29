package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ValueFormat("")

// ValueFormat represents the format of a sampled value as defined in OCPP 1.6.
type ValueFormat string

// Alias for shorter constant names within this package.
type vf = ValueFormat

// ValueFormat enumeration values as defined in OCPP 1.6.
const (
	// ValueFormatRaw indicates the data is a raw value (default).
	ValueFormatRaw vf = "Raw"
	// ValueFormatSignedData indicates the data contains a digitally signed
	// binary block. This format is EXPERIMENTAL and may be deprecated in
	// future versions.
	ValueFormatSignedData vf = "SignedData"
)

// IsValid checks if the ValueFormat value is valid per OCPP 1.6.
func (v ValueFormat) IsValid() bool {
	switch v {
	case ValueFormatRaw, ValueFormatSignedData:
		return true
	default:
		return false
	}
}

// String returns the string representation of ValueFormat.
func (v ValueFormat) String() string {
	return string(v)
}

// ParseValueFormat returns the ValueFormat whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.49. The match is case-sensitive and
// input is not trimmed. For example, ParseValueFormat("Raw") returns
// ValueFormatRaw, but ParseValueFormat("raw") returns an error.
//
// ParseValueFormat returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the ValueFormat values. This includes an empty input.
func ParseValueFormat(input string) (ValueFormat, error) {
	return parseEnum[ValueFormat](input, "ValueFormat", "7.49")
}
