package ocpp16types_test

import (
	"fmt"

	st "github.com/aasanchez/ocpp16types"
)

func ExampleNewChargingSchedulePeriod() {
	limit, err := st.NewDecimal("16.5")
	if err != nil {
		fmt.Println(err)

		return
	}

	phases, err := st.NewInteger(3)
	if err != nil {
		fmt.Println(err)

		return
	}

	period, err := st.NewChargingSchedulePeriod(st.ChargingSchedulePeriodFields{
		StartPeriod:  st.Integer{},
		Limit:        limit,
		NumberPhases: &phases,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(period)
	// Output:
	// ChargingSchedulePeriod{StartPeriod: 0, Limit: 16.5, NumberPhases: 3}
}

// ExampleNewChargingSchedulePeriod_oneFractionDigit shows the rule of
// section 7.14: limit "Accepts at most one digit fraction (e.g. 8.1)".
func ExampleNewChargingSchedulePeriod_oneFractionDigit() {
	for _, text := range []string{"8.10", "8.15"} {
		limit, err := st.NewDecimal(text)
		if err != nil {
			fmt.Println(err)

			return
		}

		_, err = st.NewChargingSchedulePeriod(st.ChargingSchedulePeriodFields{
			StartPeriod: st.Integer{},
			Limit:       limit,
		})
		fmt.Printf("%s: %v\n", text, err)
	}
	// Output:
	// 8.10: <nil>
	// 8.15: limit: invalid value (4 bytes): Accepts at most one digit fraction (e.g. 8.1) (decimal, OCPP 1.6 section 7.14)
}
