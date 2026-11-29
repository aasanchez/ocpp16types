package ocpp16types_test

import (
	"fmt"

	st "github.com/aasanchez/ocpp16types"
)

func ExampleNewChargingSchedulePeriod() {
	phases := 3

	period, err := st.NewChargingSchedulePeriod(st.ChargingSchedulePeriodInput{
		StartPeriod:  0,
		Limit:        32.0,
		NumberPhases: &phases,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(period.StartPeriod().String())
	fmt.Println(period.Limit())
	fmt.Println(period.NumberPhases().String())
	// Output:
	// 0
	// 32
	// 3
}

// numberPhases is optional. When it is absent and a number of phases is
// needed, numberPhases=3 will be assumed (OCPP 1.6 sections 7.13 and 7.14).
// NumberPhases returns nil; the package does not fill in the default.
func ExampleNewChargingSchedulePeriod_minimal() {
	period, err := st.NewChargingSchedulePeriod(st.ChargingSchedulePeriodInput{
		StartPeriod: 900,
		Limit:       16.0,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(period.StartPeriod().String())
	fmt.Println(period.Limit())
	fmt.Println(period.NumberPhases() == nil)
	// Output:
	// 900
	// 16
	// true
}
