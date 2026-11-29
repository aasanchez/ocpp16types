package ocpp16types_test

import (
	"errors"
	"fmt"

	st "github.com/aasanchez/ocpp16types"
)

func ExampleNewChargingSchedule() {
	duration := 3600
	startSchedule := "2026-06-01T08:00:00Z"
	minRate := "6"

	schedule, err := st.NewChargingSchedule(st.ChargingScheduleInput{
		Duration:         &duration,
		ChargingRateUnit: st.ChargingRateUnitTypeA.String(),
		ChargingSchedulePeriod: []st.ChargingSchedulePeriodInput{
			{StartPeriod: 0, Limit: "32"},
			{StartPeriod: 1800, Limit: "16"},
		},
		MinChargingRate: &minRate,
		StartSchedule:   &startSchedule,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(schedule.ChargingRateUnit().String())
	fmt.Println(len(schedule.ChargingSchedulePeriod()))
	fmt.Println(schedule.Duration().String())
	// Output:
	// A
	// 2
	// 3600
}

func ExampleNewChargingSchedule_minimal() {
	schedule, err := st.NewChargingSchedule(st.ChargingScheduleInput{
		ChargingRateUnit: st.ChargingRateUnitTypeW.String(),
		ChargingSchedulePeriod: []st.ChargingSchedulePeriodInput{
			{StartPeriod: 0, Limit: "7400"},
		},
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(schedule.ChargingRateUnit().String())
	fmt.Println(schedule.Duration() == nil)
	// Output:
	// W
	// true
}

// The startPeriod of the first ChargingSchedulePeriod SHALL always be 0
// (OCPP 1.6 section 7.13). A schedule whose first period starts later is
// rejected.
func ExampleNewChargingSchedule_firstStartPeriodNotZero() {
	_, err := st.NewChargingSchedule(st.ChargingScheduleInput{
		ChargingRateUnit: "A",
		ChargingSchedulePeriod: []st.ChargingSchedulePeriodInput{
			{StartPeriod: 600, Limit: "16"},
		},
	})

	fmt.Println(errors.Is(err, st.ErrInvalidValue))
	fmt.Println(err)
	// Output:
	// true
	// chargingSchedulePeriod[0].startPeriod: invalid value (3 bytes): The startPeriod of the first ChargingSchedulePeriod SHALL always be 0 (errata v4.0 4.17) (integer, OCPP 1.6 section 7.13)
}
