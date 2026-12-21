//go:build !functional && !integration

package ocpp16types_test

import (
	"errors"
	"fmt"

	types "github.com/evcorehq/ocpp16types"
)

// ExampleParseAuthorizationStatus shows that the match is exact: the spec
// spelling "Accepted" (section 7.2) is accepted, "accepted" is not.
func ExampleParseAuthorizationStatus() {
	status, err := types.ParseAuthorizationStatus("Accepted")
	fmt.Println(status == types.AuthorizationStatusAccepted, err)

	_, err = types.ParseAuthorizationStatus("accepted")
	fmt.Println(errors.Is(err, types.ErrInvalidValue))
	fmt.Println(err)
	// Output:
	// true <nil>
	// true
	// invalid value (8 bytes): not a value of the AuthorizationStatus enumeration (AuthorizationStatus, OCPP 1.6 section 7.2)
}

// ExampleParseMeasurand parses a Measurand that a Charge Point sends in a
// SampledValue (section 7.31).
func ExampleParseMeasurand() {
	measurand, err := types.ParseMeasurand("Energy.Active.Import.Register")
	fmt.Println(measurand == types.MeasurandEnergyActiveImportRegister, err)
	// Output:
	// true <nil>
}

// ExampleParseUnitOfMeasure shows why the match is case-sensitive: in
// section 7.45, "kWh" is a unit and "KWH" is not.
func ExampleParseUnitOfMeasure() {
	unit, err := types.ParseUnitOfMeasure("kWh")
	fmt.Println(unit, err)

	_, err = types.ParseUnitOfMeasure("KWH")
	fmt.Println(errors.Is(err, types.ErrInvalidValue))
	// Output:
	// kWh <nil>
	// true
}

// ExampleParseChargePointStatus shows that Parse does not trim spaces, and
// that an empty input wraps ErrEmptyValue, not ErrInvalidValue.
func ExampleParseChargePointStatus() {
	_, err := types.ParseChargePointStatus(" Available")
	fmt.Println(errors.Is(err, types.ErrInvalidValue))

	_, err = types.ParseChargePointStatus("")
	fmt.Println(errors.Is(err, types.ErrEmptyValue))
	fmt.Println(err)
	// Output:
	// true
	// true
	// value cannot be empty: the empty string is not a value of the ChargePointStatus enumeration (ChargePointStatus, OCPP 1.6 section 7.7)
}
