//go:build !functional && !integration

package ocpp16types_test

import (
	"fmt"

	types "github.com/evcorehq/ocpp16types"
)

func ExampleNewSampledValue() {
	measurand, err := types.ParseMeasurand("Energy.Active.Import.Register")
	if err != nil {
		fmt.Println(err)

		return
	}

	unit := types.UnitOfMeasureKWh

	sampledValue, err := types.NewSampledValue(types.SampledValueFields{
		Value:     "12.5",
		Context:   nil,
		Format:    nil,
		Measurand: &measurand,
		Phase:     nil,
		Location:  nil,
		Unit:      &unit,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(sampledValue)
	// Output:
	// SampledValue{value: 12.5, measurand: Energy.Active.Import.Register, unit: kWh}
}

// ExampleNewSampledValue_notPrintableASCII shows the rule of section 2.2:
// a String field allows only printable ASCII.
func ExampleNewSampledValue_notPrintableASCII() {
	_, err := types.NewSampledValue(types.SampledValueFields{
		Value:     "21 °C",
		Context:   nil,
		Format:    nil,
		Measurand: nil,
		Phase:     nil,
		Location:  nil,
		Unit:      nil,
	})
	fmt.Println(err)
	// Output:
	// value: invalid value (6 bytes): only printable ASCII allowed (String, OCPP 1.6 section 2.2)
}

// ExampleNewMeterValue builds a MeterValue from SampledValue values that
// are already validated.
func ExampleNewMeterValue() {
	timestamp, err := types.NewDateTime("2025-01-02T15:00:00Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	// With no optional field set, the spec defaults apply (section 7.43):
	// context Sample.Periodic, format Raw, measurand
	// Energy.Active.Import.Register, location Outlet, and unit Wh, because
	// the default measurand is an Energy type. So "1250" reads as an
	// energy register of 1250 Wh. SampledValue keeps the fields absent; it
	// does not fill in the defaults.
	energy, err := types.NewSampledValue(
		types.SampledValueFields{
			Value:     "1250",
			Context:   nil,
			Format:    nil,
			Measurand: nil,
			Phase:     nil,
			Location:  nil,
			Unit:      nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	meterValue, err := types.NewMeterValue(types.MeterValueFields{
		Timestamp:    timestamp,
		SampledValue: []types.SampledValue{energy},
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(meterValue)

	_, err = types.NewMeterValue(types.MeterValueFields{
		Timestamp:    timestamp,
		SampledValue: nil,
	})
	fmt.Println(err)
	// Output:
	// MeterValue{timestamp: 2025-01-02T15:00:00Z, sampledValue: [1 item]}
	// sampledValue: value cannot be empty: one or more measured values [cardinality 1..*] (SampledValue, OCPP 1.6 section 7.33)
}
