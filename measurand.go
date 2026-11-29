package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = Measurand("")

// Measurand is the OCPP 1.6 enumeration Measurand: "Allowable values of the
// optional "measurand" field of a Value element, as used in MeterValues.req
// and StopTransaction.req messages. Default value of "measurand" is always
// "Energy.Active.Import.Register""
//
// The spec also says: "Import is energy flow from the Grid to the Charge
// Point, EV or other load. Export is energy flow from the EV to the Charge
// Point and/or from the Charge Point to the Grid."
//
// The spec also says: "All "Register" values relating to a single charging
// transaction, or a non-transactional consumer (e.g. charge point internal
// power supply, overall supply) MUST be monotonically increasing in time."
// That rule applies to a series of messages, so this type does not check it.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.31 Measurand.
type Measurand string

// Alias for shorter constant names within this package.
type m = Measurand

// Measurand values, as defined in OCPP 1.6 Edition 2, section 7.31.
const (
	// MeasurandCurrentExport is "Current.Export": "Instantaneous current
	// flow from EV"
	MeasurandCurrentExport m = "Current.Export"
	// MeasurandCurrentImport is "Current.Import": "Instantaneous current
	// flow to EV"
	MeasurandCurrentImport m = "Current.Import"
	// MeasurandCurrentOffered is "Current.Offered": "Maximum current
	// offered to EV"
	MeasurandCurrentOffered m = "Current.Offered"
	// MeasurandEnergyActiveExportRegister is
	// "Energy.Active.Export.Register": "Numerical value read from the
	// "active electrical energy" (Wh or kWh) register of the (most
	// authoritative) electrical meter measuring energy exported (to the
	// grid)."
	MeasurandEnergyActiveExportRegister m = "Energy.Active.Export.Register"
	// MeasurandEnergyActiveImportRegister is
	// "Energy.Active.Import.Register": "Numerical value read from the
	// "active electrical energy" (Wh or kWh) register of the (most
	// authoritative) electrical meter measuring energy imported (from
	// the grid supply)."
	MeasurandEnergyActiveImportRegister m = "Energy.Active.Import.Register"
	// MeasurandEnergyReactiveExportRegister is
	// "Energy.Reactive.Export.Register": "Numerical value read from the
	// "reactive electrical energy" (VARh or kVARh) register of the (most
	// authoritative) electrical meter measuring energy exported (to the
	// grid)."
	MeasurandEnergyReactiveExportRegister m = "Energy.Reactive.Export.Register"
	// MeasurandEnergyReactiveImportRegister is
	// "Energy.Reactive.Import.Register": "Numerical value read from the
	// "reactive electrical energy" (VARh or kVARh) register of the (most
	// authoritative) electrical meter measuring energy imported (from
	// the grid supply)."
	MeasurandEnergyReactiveImportRegister m = "Energy.Reactive.Import.Register"
	// MeasurandEnergyActiveExportInterval is
	// "Energy.Active.Export.Interval": "Absolute amount of "active
	// electrical energy" (Wh or kWh) exported (to the grid) during an
	// associated time "interval", specified by a Metervalues
	// ReadingContext, and applicable interval duration configuration
	// values (in seconds) for "ClockAlignedDataInterval" and
	// "MeterValueSampleInterval"."
	MeasurandEnergyActiveExportInterval m = "Energy.Active.Export.Interval"
	// MeasurandEnergyActiveImportInterval is
	// "Energy.Active.Import.Interval": "Absolute amount of "active
	// electrical energy" (Wh or kWh) imported (from the grid supply)
	// during an associated time "interval", specified by a Metervalues
	// ReadingContext, and applicable interval duration configuration
	// values (in seconds) for "ClockAlignedDataInterval" and
	// "MeterValueSampleInterval"."
	MeasurandEnergyActiveImportInterval m = "Energy.Active.Import.Interval"
	// MeasurandEnergyReactiveExportInterval is
	// "Energy.Reactive.Export.Interval": "Absolute amount of "reactive
	// electrical energy" (VARh or kVARh) exported (to the grid) during
	// an associated time "interval", specified by a Metervalues
	// ReadingContext, and applicable interval duration configuration
	// values (in seconds) for "ClockAlignedDataInterval" and
	// "MeterValueSampleInterval"."
	MeasurandEnergyReactiveExportInterval m = "Energy.Reactive.Export.Interval"
	// MeasurandEnergyReactiveImportInterval is
	// "Energy.Reactive.Import.Interval": "Absolute amount of "reactive
	// electrical energy" (VARh or kVARh) imported (from the grid supply)
	// during an associated time "interval", specified by a Metervalues
	// ReadingContext, and applicable interval duration configuration
	// values (in seconds) for "ClockAlignedDataInterval" and
	// "MeterValueSampleInterval"."
	MeasurandEnergyReactiveImportInterval m = "Energy.Reactive.Import.Interval"
	// MeasurandFrequency is "Frequency": "Instantaneous reading of
	// powerline frequency. NOTE: OCPP 1.6 does not have a UnitOfMeasure
	// for frequency, the UnitOfMeasure for any SampledValue with
	// measurand: Frequency is Hertz."
	MeasurandFrequency m = "Frequency"
	// MeasurandPowerActiveExport is "Power.Active.Export":
	// "Instantaneous active power exported by EV. (W or kW)"
	MeasurandPowerActiveExport m = "Power.Active.Export"
	// MeasurandPowerActiveImport is "Power.Active.Import":
	// "Instantaneous active power imported by EV. (W or kW)"
	MeasurandPowerActiveImport m = "Power.Active.Import"
	// MeasurandPowerFactor is "Power.Factor": "Instantaneous power
	// factor of total energy flow"
	MeasurandPowerFactor m = "Power.Factor"
	// MeasurandPowerOffered is "Power.Offered": "Maximum power offered
	// to EV"
	MeasurandPowerOffered m = "Power.Offered"
	// MeasurandPowerReactiveExport is "Power.Reactive.Export":
	// "Instantaneous reactive power exported by EV. (var or kvar)"
	MeasurandPowerReactiveExport m = "Power.Reactive.Export"
	// MeasurandPowerReactiveImport is "Power.Reactive.Import":
	// "Instantaneous reactive power imported by EV. (var or kvar)"
	MeasurandPowerReactiveImport m = "Power.Reactive.Import"
	// MeasurandRPM is "RPM": "Fan speed in RPM"
	MeasurandRPM m = "RPM"
	// MeasurandSoC is "SoC": "State of charge of charging vehicle in
	// percentage"
	MeasurandSoC m = "SoC"
	// MeasurandTemperature is "Temperature": "Temperature reading inside
	// Charge Point."
	MeasurandTemperature m = "Temperature"
	// MeasurandVoltage is "Voltage": "Instantaneous AC RMS supply
	// voltage"
	MeasurandVoltage m = "Voltage"
)

// IsValid reports whether the value is one of the Measurand values in OCPP
// 1.6 Edition 2, section 7.31.
func (m Measurand) IsValid() bool {
	switch m {
	case MeasurandCurrentExport,
		MeasurandCurrentImport,
		MeasurandCurrentOffered,
		MeasurandEnergyActiveExportRegister,
		MeasurandEnergyActiveImportRegister,
		MeasurandEnergyReactiveExportRegister,
		MeasurandEnergyReactiveImportRegister,
		MeasurandEnergyActiveExportInterval,
		MeasurandEnergyActiveImportInterval,
		MeasurandEnergyReactiveExportInterval,
		MeasurandEnergyReactiveImportInterval,
		MeasurandFrequency,
		MeasurandPowerActiveExport,
		MeasurandPowerActiveImport,
		MeasurandPowerFactor,
		MeasurandPowerOffered,
		MeasurandPowerReactiveExport,
		MeasurandPowerReactiveImport,
		MeasurandRPM,
		MeasurandSoC,
		MeasurandTemperature,
		MeasurandVoltage:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (m Measurand) String() string {
	return string(m)
}

// ParseMeasurand returns the Measurand whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.31. The match is case-sensitive and input is
// not trimmed. For example, ParseMeasurand("Current.Export") returns
// MeasurandCurrentExport, but ParseMeasurand("current.export") returns an
// error.
//
// ParseMeasurand returns a *ValidationError that wraps ErrInvalidValue if input
// is not one of the Measurand values. This includes an empty input.
func ParseMeasurand(input string) (Measurand, error) {
	return parseEnum[Measurand](input, "Measurand", "7.31")
}
