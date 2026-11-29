package ocpp16types_test

import (
	"fmt"

	st "github.com/aasanchez/ocpp16types"
)

func ExampleChargingRateUnitType_IsValid() {
	fmt.Println(st.ChargingRateUnitTypeW.IsValid())
	fmt.Println(st.ChargingRateUnitTypeA.IsValid())
	// Values are case sensitive: "w" is not a ChargingRateUnitType.
	fmt.Println(st.ChargingRateUnitType("w").IsValid())
	// Output:
	// true
	// true
	// false
}

func ExampleChargingRateUnitType_String() {
	fmt.Println(st.ChargingRateUnitTypeW.String())
	fmt.Println(st.ChargingRateUnitTypeA.String())
	// Output:
	// W
	// A
}
