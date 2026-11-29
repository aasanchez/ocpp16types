package ocpp16types_test

import (
	"fmt"
	"strconv"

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
	// ChargingSchedulePeriod{startPeriod: 0, limit: 16.5, numberPhases: 3}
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

// ExampleNewChargingSchedulePeriod_wireText shows why limit should be built
// from the wire text with NewDecimal. As text, 8.10000000000000001 keeps all
// its fraction digits and fails the rule "Accepts at most one digit fraction
// (e.g. 8.1)" (section 7.14). Parsed to a float64 first, it rounds to 8.1
// and passes.
func ExampleNewChargingSchedulePeriod_wireText() {
	const wireText = "8.10000000000000001"

	exact, err := st.NewDecimal(wireText)
	if err != nil {
		fmt.Println(err)

		return
	}

	parsed, err := strconv.ParseFloat(wireText, 64)
	if err != nil {
		fmt.Println(err)

		return
	}

	rounded, err := st.NewDecimal(strconv.FormatFloat(parsed, 'f', -1, 64))
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, limit := range []st.Decimal{exact, rounded} {
		_, err = st.NewChargingSchedulePeriod(st.ChargingSchedulePeriodFields{
			StartPeriod: st.Integer{},
			Limit:       limit,
		})
		fmt.Printf("%s: %v\n", limit, err)
	}
	// Output:
	// 8.10000000000000001: limit: invalid value (19 bytes): Accepts at most one digit fraction (e.g. 8.1) (decimal, OCPP 1.6 section 7.14)
	// 8.1: <nil>
}
