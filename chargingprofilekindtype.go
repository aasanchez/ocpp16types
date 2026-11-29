package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ChargingProfileKindType("")

// ChargingProfileKindType represents the kind of charging profile
// as defined in OCPP 1.6.
type ChargingProfileKindType string

// ChargingProfileKindType enumeration values as defined in OCPP 1.6.
const (
	// ChargingProfileKindAbsolute indicates an absolute schedule with fixed
	// time slots.
	ChargingProfileKindAbsolute ChargingProfileKindType = "Absolute"
	// ChargingProfileKindRecurring indicates a recurring schedule that
	// repeats based on recurrencyKind.
	ChargingProfileKindRecurring ChargingProfileKindType = "Recurring"
	// ChargingProfileKindRelative indicates a schedule relative to the start
	// of the transaction.
	ChargingProfileKindRelative ChargingProfileKindType = "Relative"
)

// IsValid checks if the ChargingProfileKindType value is valid per OCPP 1.6.
func (c ChargingProfileKindType) IsValid() bool {
	switch c {
	case ChargingProfileKindAbsolute,
		ChargingProfileKindRecurring,
		ChargingProfileKindRelative:
		return true
	default:
		return false
	}
}

// String returns the string representation of ChargingProfileKindType.
func (c ChargingProfileKindType) String() string {
	return string(c)
}

// ParseChargingProfileKindType returns the ChargingProfileKindType whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.9. The match is case-sensitive and
// input is not trimmed. For example, ParseChargingProfileKindType("Absolute") returns
// ChargingProfileKindAbsolute, but ParseChargingProfileKindType("absolute") returns an error.
//
// ParseChargingProfileKindType returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the ChargingProfileKindType values. This includes an empty input.
func ParseChargingProfileKindType(input string) (ChargingProfileKindType, error) {
	return parseEnum[ChargingProfileKindType](input, "ChargingProfileKindType", "7.9")
}
