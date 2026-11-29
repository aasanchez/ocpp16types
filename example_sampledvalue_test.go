package ocpp16types_test

import (
	"fmt"

	st "github.com/aasanchez/ocpp16types"
)

func ExampleNewSampledValue() {
	context := "Sample.Periodic"
	measurand := "Energy.Active.Import.Register"
	location := "Outlet"
	unit := "Wh"

	sv, err := st.NewSampledValue(st.SampledValueInput{
		Value:     "1234.5",
		Context:   &context,
		Measurand: &measurand,
		Location:  &location,
		Unit:      &unit,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(sv.Value())
	fmt.Println(sv.Measurand().String())
	fmt.Println(sv.Unit().String())
	// Output:
	// 1234.5
	// Energy.Active.Import.Register
	// Wh
}

func ExampleNewSampledValue_minimal() {
	sv, err := st.NewSampledValue(st.SampledValueInput{
		Value: "42",
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(sv.Value())
	fmt.Println(sv.Context() == nil)
	// Output:
	// 42
	// true
}

func ExampleNewSampledValue_emptyValue() {
	// OCPP 1.6 section 7.43 sets no minimum length for value, so an empty
	// string is valid.
	sv, err := st.NewSampledValue(st.SampledValueInput{
		Value: "",
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Printf("%q\n", sv.Value())
	// Output:
	// ""
}

func ExampleNewSampledValue_invalid() {
	_, err := st.NewSampledValue(st.SampledValueInput{
		Value: "\xff",
	})
	if err != nil {
		fmt.Println(err)

		return
	}
	// Output:
	// NewSampledValue: Value: invalid value: not valid UTF-8
}
