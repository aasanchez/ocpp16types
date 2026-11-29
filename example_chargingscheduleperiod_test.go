package ocpp16types_test

import (
	"fmt"
	"math"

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

// ExampleNewChargingSchedulePeriod_limitValues shows that a limit must be
// a decimal number. OCPP 1.6 section 7.14 states no minimum value, so a
// negative limit is accepted, but NaN and infinite values are rejected.
func ExampleNewChargingSchedulePeriod_limitValues() {
	negative, err := st.NewChargingSchedulePeriod(st.ChargingSchedulePeriodInput{
		StartPeriod: 0,
		Limit:       -10.0,
	})
	fmt.Println(negative.Limit(), err)

	_, err = st.NewChargingSchedulePeriod(st.ChargingSchedulePeriodInput{
		StartPeriod: 0,
		Limit:       math.NaN(),
	})
	fmt.Println(err)
	// Output:
	// -10 <nil>
	// limit: invalid value (3 bytes): a finite number (NaN and infinity are not decimal numbers) (decimal)
}
