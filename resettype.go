package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ResetType("")

// ResetType represents the type of reset to perform on a Charge Point.
type ResetType string

// ResetType enumeration values as defined in OCPP 1.6.
const (
	// ResetTypeHard requests a hard reset.
	ResetTypeHard ResetType = "Hard"
	// ResetTypeSoft requests a soft reset.
	ResetTypeSoft ResetType = "Soft"
)

// IsValid checks if the ResetType value is valid per OCPP 1.6.
func (r ResetType) IsValid() bool {
	switch r {
	case ResetTypeHard, ResetTypeSoft:
		return true
	default:
		return false
	}
}

// String returns the string representation of ResetType.
func (r ResetType) String() string {
	return string(r)
}

// ParseResetType returns the ResetType whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.42. The match is case-sensitive and
// input is not trimmed. For example, ParseResetType("Hard") returns
// ResetTypeHard, but ParseResetType("hard") returns an error.
//
// ParseResetType returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the ResetType values. This includes an empty input.
func ParseResetType(input string) (ResetType, error) {
	return parseEnum[ResetType](input, "ResetType", "7.42")
}
