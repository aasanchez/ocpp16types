package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ChargingRateUnitType("")

// ChargingRateUnitType is the OCPP 1.6 enumeration ChargingRateUnitType:
// "Unit in which a charging schedule is defined, as used in:
// GetCompositeSchedule.req and ChargingSchedule"
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.12 ChargingRateUnitType.
type ChargingRateUnitType string

// [ChargingRateUnitType] values, as defined in OCPP 1.6 Edition 2, section
// 7.12.
const (
	// ChargingRateUnitTypeW is "W": "Watts (power). This is the TOTAL
	// allowed charging power. If used for AC Charging, the phase current
	// should be calculated via: Current per phase = Power / (Line
	// Voltage * Number of Phases). The 'Line Voltage' used in the
	// calculation is not the measured voltage, but the set voltage for
	// the area (hence, 230 of 110 volt). The 'Number of Phases' is the
	// numberPhases from the ChargingSchedulePeriod. It is usually more
	// convenient to use this for DC charging. Note that if numberPhases
	// in a ChargingSchedulePeriod is absent, 3 SHALL be assumed."
	ChargingRateUnitTypeW ChargingRateUnitType = "W"
	// ChargingRateUnitTypeA is "A": "Amperes (current). The amount of
	// Ampere per phase, not the sum of all phases. It is usually more
	// convenient to use this for AC charging."
	ChargingRateUnitTypeA ChargingRateUnitType = "A"
)

// IsValid reports whether the value is one of the [ChargingRateUnitType] values
// in OCPP 1.6 Edition 2, section 7.12.
func (c ChargingRateUnitType) IsValid() bool {
	switch c {
	case ChargingRateUnitTypeW,
		ChargingRateUnitTypeA:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ChargingRateUnitType) String() string {
	return string(c)
}

// ParseChargingRateUnitType returns the [ChargingRateUnitType] whose value is
// exactly input, as spelled in OCPP 1.6 Edition 2, section 7.12. The match is
// case-sensitive and input is not trimmed. For example,
// ParseChargingRateUnitType("W") returns ChargingRateUnitTypeW, but
// ParseChargingRateUnitType("w") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ChargingRateUnitType values of section 7.12.
func ParseChargingRateUnitType(input string) (ChargingRateUnitType, error) {
	return parseEnum[ChargingRateUnitType](
		input,
		"ChargingRateUnitType",
		"7.12",
	)
}
