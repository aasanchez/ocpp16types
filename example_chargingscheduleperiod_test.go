package ocpp16types_test

import (
	"fmt"

	st "github.com/aasanchez/ocpp16types"
)

func ExampleNewChargingSchedulePeriod() {
	phases := 3

	period, err := st.NewChargingSchedulePeriod(st.ChargingSchedulePeriodInput{
		StartPeriod:  0,
		Limit:        "32",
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
		Limit:       "16",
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

// ExampleNewChargingSchedulePeriod_limitValues shows that a limit is the
// decimal text from the wire. OCPP 1.6 section 7.14 states no minimum
// value, so a negative limit is accepted. Text that is not decimal notation
// fails.
func ExampleNewChargingSchedulePeriod_limitValues() {
	negative, err := st.NewChargingSchedulePeriod(st.ChargingSchedulePeriodInput{
		StartPeriod: 0,
		Limit:       "-10.0",
	})
	fmt.Println(negative.Limit(), err)

	_, err = st.NewChargingSchedulePeriod(st.ChargingSchedulePeriodInput{
		StartPeriod: 0,
		Limit:       "NaN",
	})
	fmt.Println(err)
	// Output:
	// -10 <nil>
	// limit: invalid value (3 bytes): decimal notation: an optional sign, digits, and an optional decimal point followed by digits (decimal, OCPP 1.6 section 7.14)
}

// ExampleNewChargingSchedulePeriod_exactText shows why limit is text. As a
// float64, 8.10000000000000001 reads as 8.1 and would pass. As text it
// keeps all its fraction digits, so the rule "Accepts at most one digit
// fraction (e.g. 8.1)" (section 7.14) is checked on the digits that were
// sent.
func ExampleNewChargingSchedulePeriod_exactText() {
	_, err := st.NewChargingSchedulePeriod(st.ChargingSchedulePeriodInput{
		StartPeriod: 0,
		Limit:       "8.10000000000000001",
	})
	fmt.Println(err)
	// Output:
	// limit: invalid value (19 bytes): Accepts at most one digit fraction (e.g. 8.1) (decimal, OCPP 1.6 section 7.14)
}

// ExampleNewChargingSchedulePeriod_fromFloat64 shows how to set limit from
// a float64: convert it with NewDecimalFromFloat64 and pass its text.
func ExampleNewChargingSchedulePeriod_fromFloat64() {
	rate, err := st.NewDecimalFromFloat64(7.5)
	if err != nil {
		fmt.Println(err)

		return
	}

	period, err := st.NewChargingSchedulePeriod(st.ChargingSchedulePeriodInput{
		StartPeriod: 0,
		Limit:       rate.String(),
	})
	fmt.Println(period.Limit(), err)
	// Output:
	// 7.5 <nil>
}
