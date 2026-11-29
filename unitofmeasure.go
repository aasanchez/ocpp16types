package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = UnitOfMeasure("")

// UnitOfMeasure represents the unit of a measurement as defined in OCPP 1.6.
type UnitOfMeasure string

// Alias for shorter constant names within this package.
type uom = UnitOfMeasure

// UnitOfMeasure enumeration values as defined in OCPP 1.6.
const (
	// UnitOfMeasureWh is watt-hours (energy).
	UnitOfMeasureWh uom = "Wh"
	// UnitOfMeasureKWh is kilowatt-hours (energy).
	UnitOfMeasureKWh uom = "kWh"
	// UnitOfMeasureVarh is var-hours (reactive energy).
	UnitOfMeasureVarh uom = "varh"
	// UnitOfMeasureKvarh is kilovar-hours (reactive energy).
	UnitOfMeasureKvarh uom = "kvarh"
	// UnitOfMeasureW is watts (power).
	UnitOfMeasureW uom = "W"
	// UnitOfMeasureKW is kilowatts (power).
	UnitOfMeasureKW uom = "kW"
	// UnitOfMeasureVA is volt-amperes (apparent power).
	UnitOfMeasureVA uom = "VA"
	// UnitOfMeasureKVA is kilovolt-amperes (apparent power).
	UnitOfMeasureKVA uom = "kVA"
	// UnitOfMeasureVar is vars (reactive power).
	UnitOfMeasureVar uom = "var"
	// UnitOfMeasureKvar is kilovars (reactive power).
	UnitOfMeasureKvar uom = "kvar"
	// UnitOfMeasureA is amperes (current).
	UnitOfMeasureA uom = "A"
	// UnitOfMeasureV is volts (voltage).
	UnitOfMeasureV uom = "V"
	// UnitOfMeasureCelsius is degrees Celsius (temperature).
	UnitOfMeasureCelsius uom = "Celsius"
	// UnitOfMeasureFahrenheit is degrees Fahrenheit (temperature).
	UnitOfMeasureFahrenheit uom = "Fahrenheit"
	// UnitOfMeasureK is Kelvin (temperature).
	UnitOfMeasureK uom = "K"
	// UnitOfMeasurePercent is a percentage value.
	UnitOfMeasurePercent uom = "Percent"
)

// IsValid checks if the UnitOfMeasure value is valid per OCPP 1.6.
func (u UnitOfMeasure) IsValid() bool {
	switch u {
	case UnitOfMeasureWh,
		UnitOfMeasureKWh,
		UnitOfMeasureVarh,
		UnitOfMeasureKvarh,
		UnitOfMeasureW,
		UnitOfMeasureKW,
		UnitOfMeasureVA,
		UnitOfMeasureKVA,
		UnitOfMeasureVar,
		UnitOfMeasureKvar,
		UnitOfMeasureA,
		UnitOfMeasureV,
		UnitOfMeasureCelsius,
		UnitOfMeasureFahrenheit,
		UnitOfMeasureK,
		UnitOfMeasurePercent:
		return true
	default:
		return false
	}
}

// String returns the string representation of UnitOfMeasure.
func (u UnitOfMeasure) String() string {
	return string(u)
}

// ParseUnitOfMeasure returns the UnitOfMeasure whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.45. The match is case-sensitive and
// input is not trimmed. For example, ParseUnitOfMeasure("Wh") returns
// UnitOfMeasureWh, but ParseUnitOfMeasure("wh") returns an error.
//
// ParseUnitOfMeasure returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the UnitOfMeasure values. This includes an empty input.
func ParseUnitOfMeasure(input string) (UnitOfMeasure, error) {
	return parseEnum[UnitOfMeasure](input, "UnitOfMeasure", "7.45")
}
