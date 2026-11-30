package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ChargingProfileKindType("")

// ChargingProfileKindType is the OCPP 1.6 enumeration
// ChargingProfileKindType: "Kind of charging profile, as used in:
// ChargingProfile."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.9 ChargingProfileKindType.
type ChargingProfileKindType string

// [ChargingProfileKindType] values, as defined in OCPP 1.6 Edition 2, section
// 7.9.
const (
	// ChargingProfileKindTypeAbsolute is "Absolute": "Schedule periods are
	// relative to a fixed point in time defined in the schedule."
	ChargingProfileKindTypeAbsolute ChargingProfileKindType = "Absolute"
	// ChargingProfileKindTypeRecurring is "Recurring": "The schedule
	// restarts periodically at the first schedule period."
	ChargingProfileKindTypeRecurring ChargingProfileKindType = "Recurring"
	// ChargingProfileKindTypeRelative is "Relative": "Schedule periods are
	// relative to a situation-specific start point (such as the start of
	// a Transaction) that is determined by the charge point."
	ChargingProfileKindTypeRelative ChargingProfileKindType = "Relative"
)

// IsValid reports whether the value is one of the [ChargingProfileKindType]
// values in OCPP 1.6 Edition 2, section 7.9.
func (c ChargingProfileKindType) IsValid() bool {
	switch c {
	case ChargingProfileKindTypeAbsolute,
		ChargingProfileKindTypeRecurring,
		ChargingProfileKindTypeRelative:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ChargingProfileKindType) String() string {
	return string(c)
}

// ParseChargingProfileKindType returns the [ChargingProfileKindType] whose
// value is exactly input, as spelled in OCPP 1.6 Edition 2, section 7.9. The
// match is case-sensitive and input is not trimmed. For example,
// ParseChargingProfileKindType("Absolute") returns
// ChargingProfileKindTypeAbsolute, but ParseChargingProfileKindType("absolute")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ChargingProfileKindType values of section 7.9.
func ParseChargingProfileKindType(
	input string,
) (ChargingProfileKindType, error) {
	return parseEnum[ChargingProfileKindType](
		input,
		"ChargingProfileKindType",
		"7.9",
	)
}
