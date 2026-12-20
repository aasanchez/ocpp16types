//go:build !functional && !integration

package ocpp16types_test

import (
	"fmt"
	"strconv"

	types "github.com/evcorehq/ocpp16types"
)

func ExampleNewChargingSchedulePeriod() {
	limit, err := types.NewDecimal("16.5")
	if err != nil {
		fmt.Println(err)

		return
	}

	const threePhases = 3

	phases, err := types.NewInteger(threePhases)
	if err != nil {
		fmt.Println(err)

		return
	}

	period, err := types.NewChargingSchedulePeriod(
		types.ChargingSchedulePeriodFields{
			StartPeriod:  types.Integer{},
			Limit:        limit,
			NumberPhases: &phases,
		},
	)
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
		limit, err := types.NewDecimal(text)
		if err != nil {
			fmt.Println(err)

			return
		}

		_, err = types.NewChargingSchedulePeriod(
			types.ChargingSchedulePeriodFields{
				StartPeriod:  types.Integer{},
				Limit:        limit,
				NumberPhases: nil,
			},
		)
		fmt.Printf("%s: %v\n", text, err)
	}
	// Output:
	// 8.10: <nil>
	// 8.15: limit: invalid value (4 bytes): accepts at most one digit fraction (e.g. 8.1) (decimal, OCPP 1.6 section 7.14)
}

// ExampleNewChargingSchedulePeriod_wireText shows why limit should be built
// from the wire text with NewDecimal. As text, 8.10000000000000001 keeps all
// its fraction digits and fails the rule "Accepts at most one digit fraction
// (e.g. 8.1)" (section 7.14). Parsed to a float64 first, it rounds to 8.1
// and passes.
func ExampleNewChargingSchedulePeriod_wireText() {
	const wireText = "8.10000000000000001"

	exact, err := types.NewDecimal(wireText)
	if err != nil {
		fmt.Println(err)

		return
	}

	const (
		bitSize           = 64 // float64
		shortestPrecision = -1 // the fewest digits that read back exactly
	)

	parsed, err := strconv.ParseFloat(wireText, bitSize)
	if err != nil {
		fmt.Println(err)

		return
	}

	rounded, err := types.NewDecimal(
		strconv.FormatFloat(parsed, 'f', shortestPrecision, bitSize),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, limit := range []types.Decimal{exact, rounded} {
		_, err = types.NewChargingSchedulePeriod(
			types.ChargingSchedulePeriodFields{
				StartPeriod:  types.Integer{},
				Limit:        limit,
				NumberPhases: nil,
			},
		)
		fmt.Printf("%s: %v\n", limit, err)
	}
	// Output:
	// 8.10000000000000001: limit: invalid value (19 bytes): accepts at most one digit fraction (e.g. 8.1) (decimal, OCPP 1.6 section 7.14)
	// 8.1: <nil>
}
