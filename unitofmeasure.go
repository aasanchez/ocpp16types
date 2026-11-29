package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = UnitOfMeasure("")

// UnitOfMeasure is the OCPP 1.6 enumeration UnitOfMeasure: "Allowable values
// of the optional "unit" field of a Value element, as used in SampledValue.
// Default value of "unit" is always "Wh"."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.45 UnitOfMeasure.
type UnitOfMeasure string

// Alias for shorter constant names within this package.
type uom = UnitOfMeasure

// UnitOfMeasure values, as defined in OCPP 1.6 Edition 2, section 7.45.
const (
	// UnitOfMeasureWh is "Wh": "Watt-hours (energy). Default."
	UnitOfMeasureWh uom = "Wh"
	// UnitOfMeasureKWh is "kWh": "kiloWatt-hours (energy)."
	UnitOfMeasureKWh uom = "kWh"
	// UnitOfMeasureVarh is "varh": "Var-hours (reactive energy)."
	UnitOfMeasureVarh uom = "varh"
	// UnitOfMeasureKvarh is "kvarh": "kilovar-hours (reactive energy)."
	UnitOfMeasureKvarh uom = "kvarh"
	// UnitOfMeasureW is "W": "Watts (power)."
	UnitOfMeasureW uom = "W"
	// UnitOfMeasureKW is "kW": "kilowatts (power)."
	UnitOfMeasureKW uom = "kW"
	// UnitOfMeasureVA is "VA": "VoltAmpere (apparent power)."
	UnitOfMeasureVA uom = "VA"
	// UnitOfMeasureKVA is "kVA": "kiloVolt Ampere (apparent power)."
	UnitOfMeasureKVA uom = "kVA"
	// UnitOfMeasureVar is "var": "Vars (reactive power)."
	UnitOfMeasureVar uom = "var"
	// UnitOfMeasureKvar is "kvar": "kilovars (reactive power)."
	UnitOfMeasureKvar uom = "kvar"
	// UnitOfMeasureA is "A": "Amperes (current)."
	UnitOfMeasureA uom = "A"
	// UnitOfMeasureV is "V": "Voltage (r.m.s. AC)."
	UnitOfMeasureV uom = "V"
	// UnitOfMeasureCelsius is "Celsius": "Degrees (temperature)."
	UnitOfMeasureCelsius uom = "Celsius"
	// UnitOfMeasureFahrenheit is "Fahrenheit": "Degrees (temperature)."
	UnitOfMeasureFahrenheit uom = "Fahrenheit"
	// UnitOfMeasureK is "K": "Degrees Kelvin (temperature)."
	UnitOfMeasureK uom = "K"
	// UnitOfMeasurePercent is "Percent": "Percentage."
	UnitOfMeasurePercent uom = "Percent"
)

// IsValid reports whether the value is one of the UnitOfMeasure values in
// OCPP 1.6 Edition 2, section 7.45.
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

// String returns the value as written in the spec.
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
