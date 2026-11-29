package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ChargingRateUnitType("")

// ChargingRateUnitType is the unit in which a charging schedule is defined,
// as used in GetCompositeSchedule.req and ChargingSchedule.
//
// Spec: OCPP 1.6 Edition 2, section 7.12 ChargingRateUnitType.
type ChargingRateUnitType string

// ChargingRateUnitType enumeration values as defined in OCPP 1.6 Edition 2,
// section 7.12.
const (
	// ChargingRateUnitTypeW is Watts (power). This is the TOTAL allowed
	// charging power. It is usually more convenient to use this for DC
	// charging.
	ChargingRateUnitTypeW ChargingRateUnitType = "W"
	// ChargingRateUnitTypeA is Amperes (current). The amount of Ampere per
	// phase, not the sum of all phases. It is usually more convenient to use
	// this for AC charging.
	ChargingRateUnitTypeA ChargingRateUnitType = "A"
)

// IsValid reports whether the value is one of the ChargingRateUnitType
// values in OCPP 1.6 Edition 2, section 7.12.
func (c ChargingRateUnitType) IsValid() bool {
	switch c {
	case ChargingRateUnitTypeW,
		ChargingRateUnitTypeA:
		return true
	default:
		return false
	}
}

// String returns the string representation of ChargingRateUnitType.
func (c ChargingRateUnitType) String() string {
	return string(c)
}

// ParseChargingRateUnitType returns the ChargingRateUnitType whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.12. The match is case-sensitive and
// input is not trimmed. For example, ParseChargingRateUnitType("W") returns
// ChargingRateUnitTypeW, but ParseChargingRateUnitType("w") returns an error.
//
// ParseChargingRateUnitType returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the ChargingRateUnitType values. This includes an empty input.
func ParseChargingRateUnitType(input string) (ChargingRateUnitType, error) {
	return parseEnum[ChargingRateUnitType](input, "ChargingRateUnitType", "7.12")
}
