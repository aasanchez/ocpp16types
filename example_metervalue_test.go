package ocpp16types_test

import (
	"fmt"

	st "github.com/aasanchez/ocpp16types"
)

func ExampleNewMeterValue() {
	mv, err := st.NewMeterValue(st.MeterValueInput{
		Timestamp: "2026-01-15T10:30:00Z",
		SampledValue: []st.SampledValueInput{
			{Value: "1500.0"},
			{Value: "230.1"},
		},
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	// SampledValue copies the list on each call: call it once and keep the
	// result.
	sampledValues := mv.SampledValue()

	fmt.Println(mv.Timestamp().String())
	fmt.Println(len(sampledValues))
	fmt.Println(sampledValues[0].Value())
	// Output:
	// 2026-01-15T10:30:00Z
	// 2
	// 1500.0
}

func ExampleNewMeterValue_invalid() {
	_, err := st.NewMeterValue(st.MeterValueInput{
		Timestamp:    "2026-01-15T10:30:00Z",
		SampledValue: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}
	// Output:
	// sampledValue: value cannot be empty: Required. One or more measured values (cardinality 1..*) (SampledValue, OCPP 1.6 section 7.33)
}
