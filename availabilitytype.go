package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = AvailabilityType("")

// AvailabilityType is the OCPP 1.6 enumeration AvailabilityType: "Requested
// availability change in ChangeAvailability.req."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.4 AvailabilityType.
type AvailabilityType string

// [AvailabilityType] values, as defined in OCPP 1.6 Edition 2, section 7.4.
const (
	// AvailabilityTypeInoperative is "Inoperative": "Charge point is not
	// available for charging."
	AvailabilityTypeInoperative AvailabilityType = "Inoperative"
	// AvailabilityTypeOperative is "Operative": "Charge point is
	// available for charging."
	AvailabilityTypeOperative AvailabilityType = "Operative"
)

// IsValid reports whether the value is one of the [AvailabilityType] values in
// OCPP 1.6 Edition 2, section 7.4.
func (a AvailabilityType) IsValid() bool {
	switch a {
	case AvailabilityTypeInoperative,
		AvailabilityTypeOperative:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (a AvailabilityType) String() string {
	return string(a)
}

// ParseAvailabilityType returns the [AvailabilityType] whose value is exactly
// input, as spelled in OCPP 1.6 Edition 2, section 7.4. The match is
// case-sensitive and input is not trimmed. For example,
// ParseAvailabilityType("Inoperative") returns AvailabilityTypeInoperative, but
// ParseAvailabilityType("inoperative") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     AvailabilityType values of section 7.4.
func ParseAvailabilityType(input string) (AvailabilityType, error) {
	return parseEnum[AvailabilityType](input, "AvailabilityType", "7.4")
}
