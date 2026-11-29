package ocpp16types_test

import (
	"fmt"

	st "github.com/aasanchez/ocpp16types"
)

// ExampleNewChargingSchedule builds a schedule of two periods: 32 A from
// the start, then 16 A after one hour. Section 7.13 (errata v4.0 item
// 4.17) says the first period SHALL start at 0.
func ExampleNewChargingSchedule() {
	firstLimit, err := st.NewDecimal("32")
	if err != nil {
		fmt.Println(err)

		return
	}

	first, err := st.NewChargingSchedulePeriod(st.ChargingSchedulePeriodFields{
		StartPeriod: st.Integer{}, // 0 seconds
		Limit:       firstLimit,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	oneHour, err := st.NewInteger(3600)
	if err != nil {
		fmt.Println(err)

		return
	}

	secondLimit, err := st.NewDecimal("16")
	if err != nil {
		fmt.Println(err)

		return
	}

	second, err := st.NewChargingSchedulePeriod(st.ChargingSchedulePeriodFields{
		StartPeriod: oneHour,
		Limit:       secondLimit,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	unit, err := st.ParseChargingRateUnitType("A")
	if err != nil {
		fmt.Println(err)

		return
	}

	schedule, err := st.NewChargingSchedule(st.ChargingScheduleFields{
		ChargingRateUnit:       unit,
		ChargingSchedulePeriod: []st.ChargingSchedulePeriod{first, second},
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
	oneMinute, err := st.NewInteger(60)
	if err != nil {
		fmt.Println(err)

		return
	}

	limit, err := st.NewDecimal("32")
	if err != nil {
		fmt.Println(err)

		return
	}

	period, err := st.NewChargingSchedulePeriod(st.ChargingSchedulePeriodFields{
		StartPeriod: oneMinute,
		Limit:       limit,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	_, err = st.NewChargingSchedule(st.ChargingScheduleFields{
		ChargingRateUnit:       st.ChargingRateUnitTypeA,
		ChargingSchedulePeriod: []st.ChargingSchedulePeriod{period},
	})
	fmt.Println(err)
	// Output:
	// chargingSchedulePeriod[0].startPeriod: invalid value (2 bytes): the startPeriod of the first ChargingSchedulePeriod SHALL always be 0. [errata v4.0 item 4.17] (integer, OCPP 1.6 section 7.13)
}
