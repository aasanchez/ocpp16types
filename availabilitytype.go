package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = AvailabilityType("")

// AvailabilityType represents the requested availability change for a Charge
// Point or connector as defined in OCPP 1.6.
type AvailabilityType string

// AvailabilityType enumeration values as defined in OCPP 1.6.
const (
	AvailabilityTypeInoperative AvailabilityType = "Inoperative"
	AvailabilityTypeOperative   AvailabilityType = "Operative"
)

// IsValid checks if the AvailabilityType value is valid per OCPP 1.6.
func (a AvailabilityType) IsValid() bool {
	switch a {
	case AvailabilityTypeInoperative,
		AvailabilityTypeOperative:
		return true
	default:
		return false
	}
}

// String returns the string representation of AvailabilityType.
func (a AvailabilityType) String() string {
	return string(a)
}

// ParseAvailabilityType returns the AvailabilityType whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.4. The match is case-sensitive and
// input is not trimmed. For example, ParseAvailabilityType("Inoperative") returns
// AvailabilityTypeInoperative, but ParseAvailabilityType("inoperative") returns an error.
//
// ParseAvailabilityType returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the AvailabilityType values. This includes an empty input.
func ParseAvailabilityType(input string) (AvailabilityType, error) {
	return parseEnum[AvailabilityType](input, "AvailabilityType", "7.4")
}
