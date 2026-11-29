package ocpp16types_test

import (
	"fmt"

	st "github.com/aasanchez/ocpp16types"
)

// newPeriod builds a ChargingSchedulePeriod for the examples.
func newPeriod(start int, limit string) (st.ChargingSchedulePeriod, error) {
	startPeriod, err := st.NewInteger(start)
	if err != nil {
		return st.ChargingSchedulePeriod{}, err
	}

	decimal, err := st.NewDecimal(limit)
	if err != nil {
		return st.ChargingSchedulePeriod{}, err
	}

	return st.NewChargingSchedulePeriod(st.ChargingSchedulePeriodFields{
		StartPeriod: startPeriod,
		Limit:       decimal,
	})
}

func ExampleNewChargingSchedule() {
	first, err := newPeriod(0, "32")
	if err != nil {
		fmt.Println(err)

		return
	}

	second, err := newPeriod(3600, "16")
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
	period, err := newPeriod(60, "32")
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
