package ocpp16types //nolint:dupl // Every enumeration file has the same layout.

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = UnitOfMeasure("")

// UnitOfMeasure is the OCPP 1.6 enumeration UnitOfMeasure: "Allowable values
// of the optional 'unit' field of a Value element, as used in SampledValue.
// Default value of 'unit' is always 'Wh'."
//
// Section 7.43 qualifies the default: "Default = 'Wh' if the (default)
// measurand is an 'Energy' type." And section 7.31 says the unit of the
// measurand Frequency is Hertz, which this enumeration does not list. The
// spec text above is quoted as written in section 7.45.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.45 UnitOfMeasure.
type UnitOfMeasure string

// [UnitOfMeasure] values, as defined in OCPP 1.6 Edition 2, section 7.45.
const (
	// UnitOfMeasureWh is "Wh": "Watt-hours (energy). Default."
	UnitOfMeasureWh UnitOfMeasure = "Wh"
	// UnitOfMeasureKWh is "kWh": "kiloWatt-hours (energy)."
	UnitOfMeasureKWh UnitOfMeasure = "kWh"
	// UnitOfMeasureVarh is "varh": "Var-hours (reactive energy)."
	UnitOfMeasureVarh UnitOfMeasure = "varh"
	// UnitOfMeasureKvarh is "kvarh": "kilovar-hours (reactive energy)."
	UnitOfMeasureKvarh UnitOfMeasure = "kvarh"
	// UnitOfMeasureW is "W": "Watts (power)."
	UnitOfMeasureW UnitOfMeasure = "W"
	// UnitOfMeasureKW is "kW": "kilowatts (power)."
	UnitOfMeasureKW UnitOfMeasure = "kW"
	// UnitOfMeasureVA is "VA": "VoltAmpere (apparent power)."
	UnitOfMeasureVA UnitOfMeasure = "VA"
	// UnitOfMeasureKVA is "kVA": "kiloVolt Ampere (apparent power)."
	UnitOfMeasureKVA UnitOfMeasure = "kVA"
	// UnitOfMeasureVar is "var": "Vars (reactive power)."
	UnitOfMeasureVar UnitOfMeasure = "var"
	// UnitOfMeasureKvar is "kvar": "kilovars (reactive power)."
	UnitOfMeasureKvar UnitOfMeasure = "kvar"
	// UnitOfMeasureA is "A": "Amperes (current)."
	UnitOfMeasureA UnitOfMeasure = "A"
	// UnitOfMeasureV is "V": "Voltage (r.m.s. AC)."
	UnitOfMeasureV UnitOfMeasure = "V"
	// UnitOfMeasureCelsius is "Celsius": "Degrees (temperature)."
	UnitOfMeasureCelsius UnitOfMeasure = "Celsius"
	// UnitOfMeasureFahrenheit is "Fahrenheit": "Degrees (temperature)."
	UnitOfMeasureFahrenheit UnitOfMeasure = "Fahrenheit"
	// UnitOfMeasureK is "K": "Degrees Kelvin (temperature)."
	UnitOfMeasureK UnitOfMeasure = "K"
	// UnitOfMeasurePercent is "Percent": "Percentage."
	UnitOfMeasurePercent UnitOfMeasure = "Percent"
)

// IsValid reports whether the value is one of the [UnitOfMeasure] values in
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

// ParseUnitOfMeasure returns the [UnitOfMeasure] whose value is exactly input,
// as spelled in OCPP 1.6 Edition 2, section 7.45. The match is case-sensitive
// and input is not trimmed. For example, ParseUnitOfMeasure("Wh") returns
// UnitOfMeasureWh, but ParseUnitOfMeasure("wh") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     UnitOfMeasure values of section 7.45.
func ParseUnitOfMeasure(input string) (UnitOfMeasure, error) {
	return parseEnum[UnitOfMeasure](input, "UnitOfMeasure", "7.45")
}
