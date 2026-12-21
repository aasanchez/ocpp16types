//go:build !functional && !integration

package ocpp16types_test

import (
	"fmt"

	types "github.com/evcorehq/ocpp16types"
)

func ExampleChargingRateUnitType_IsValid() {
	fmt.Println(types.ChargingRateUnitTypeW.IsValid())
	fmt.Println(types.ChargingRateUnitTypeA.IsValid())
	// Values are case sensitive: "w" is not a ChargingRateUnitType.
	fmt.Println(types.ChargingRateUnitType("w").IsValid())
	// Output:
	// true
	// true
	// false
}

func ExampleChargingRateUnitType_String() {
	fmt.Println(types.ChargingRateUnitTypeW.String())
	fmt.Println(types.ChargingRateUnitTypeA.String())
	// Output:
	// W
	// A
}
