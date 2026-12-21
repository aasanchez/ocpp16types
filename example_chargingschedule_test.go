//go:build !functional && !integration

package ocpp16types_test

import (
	"fmt"

	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewChargingSchedule builds a schedule of two periods: 32 A from
// the start, then 16 A after one hour. Section 7.13 (errata v4.0 item
// 4.17) says the first period SHALL start at 0.
func ExampleNewChargingSchedule() {
	firstLimit, err := types.NewDecimal("32")
	if err != nil {
		fmt.Println(err)

		return
	}

	first, err := types.NewChargingSchedulePeriod(
		types.ChargingSchedulePeriodFields{
			StartPeriod:  types.Integer{}, // 0 seconds
			Limit:        firstLimit,
			NumberPhases: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	const secondsPerHour = 3600

	oneHour, err := types.NewInteger(secondsPerHour)
	if err != nil {
		fmt.Println(err)

		return
	}

	secondLimit, err := types.NewDecimal("16")
	if err != nil {
		fmt.Println(err)

		return
	}

	second, err := types.NewChargingSchedulePeriod(
		types.ChargingSchedulePeriodFields{
			StartPeriod:  oneHour,
			Limit:        secondLimit,
			NumberPhases: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	unit, err := types.ParseChargingRateUnitType("A")
	if err != nil {
		fmt.Println(err)

		return
	}

	schedule, err := types.NewChargingSchedule(types.ChargingScheduleFields{
		Duration:               nil,
		StartSchedule:          nil,
		ChargingRateUnit:       unit,
		ChargingSchedulePeriod: []types.ChargingSchedulePeriod{first, second},
		MinChargingRate:        nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(schedule)
	// Output:
	// ChargingSchedule{chargingRateUnit: A, chargingSchedulePeriod: [2 items]}
}

// ExampleNewChargingSchedule_firstStartPeriodNotZero shows the rule of
// section 7.13 (errata v4.0 item 4.17): "The startPeriod of the first
// ChargingSchedulePeriod SHALL always be 0."
func ExampleNewChargingSchedule_firstStartPeriodNotZero() {
	const secondsPerMinute = 60

	oneMinute, err := types.NewInteger(secondsPerMinute)
	if err != nil {
		fmt.Println(err)

		return
	}

	limit, err := types.NewDecimal("32")
	if err != nil {
		fmt.Println(err)

		return
	}

	period, err := types.NewChargingSchedulePeriod(
		types.ChargingSchedulePeriodFields{
			StartPeriod:  oneMinute,
			Limit:        limit,
			NumberPhases: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	_, err = types.NewChargingSchedule(types.ChargingScheduleFields{
		Duration:               nil,
		StartSchedule:          nil,
		ChargingRateUnit:       types.ChargingRateUnitTypeA,
		ChargingSchedulePeriod: []types.ChargingSchedulePeriod{period},
		MinChargingRate:        nil,
	})
	fmt.Println(err)
	// Output:
	// chargingSchedulePeriod[0].startPeriod: invalid value (2 bytes): the startPeriod of the first ChargingSchedulePeriod SHALL always be 0. [errata v4.0 item 4.17] (integer, OCPP 1.6 section 7.13)
}
