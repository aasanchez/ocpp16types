package ocpp16types_test

import (
	"errors"
	"fmt"

	st "github.com/aasanchez/ocpp16types"
)

// ExampleParseAuthorizationStatus shows that the match is exact: the spec
// spelling "Accepted" (section 7.2) is accepted, "accepted" is not.
func ExampleParseAuthorizationStatus() {
	status, err := st.ParseAuthorizationStatus("Accepted")
	fmt.Println(status == st.AuthorizationStatusAccepted, err)

	_, err = st.ParseAuthorizationStatus("accepted")
	fmt.Println(errors.Is(err, st.ErrInvalidValue))
	fmt.Println(err)
	// Output:
	// true <nil>
	// true
	// ParseAuthorizationStatus: invalid value: "accepted" is not a valid AuthorizationStatus (OCPP 1.6 Edition 2, section 7.2)
}

// ExampleParseMeasurand parses a Measurand that a Charge Point sends in a
// SampledValue (section 7.31).
func ExampleParseMeasurand() {
	measurand, err := st.ParseMeasurand("Energy.Active.Import.Register")
	fmt.Println(measurand == st.MeasurandEnergyActiveImportRegister, err)
	// Output:
	// true <nil>
}

// ExampleParseUnitOfMeasure shows why the match is case-sensitive: in
// section 7.45, "kWh" is a unit and "KWH" is not.
func ExampleParseUnitOfMeasure() {
	unit, err := st.ParseUnitOfMeasure("kWh")
	fmt.Println(unit, err)

	_, err = st.ParseUnitOfMeasure("KWH")
	fmt.Println(errors.Is(err, st.ErrInvalidValue))
	// Output:
	// kWh <nil>
	// true
}

// ExampleParseChargePointStatus shows that Parse does not trim spaces.
func ExampleParseChargePointStatus() {
	_, err := st.ParseChargePointStatus(" Available")
	fmt.Println(errors.Is(err, st.ErrInvalidValue))
	// Output:
	// true
}
