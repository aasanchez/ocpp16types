package ocpp16types_test

import (
	"errors"
	"fmt"

	st "github.com/aasanchez/ocpp16types"
)

func ExampleNewChargingProfile() {
	recurrency := "Daily"
	validFrom := "2026-06-01T00:00:00Z"

	profile, err := st.NewChargingProfile(st.ChargingProfileInput{
		ChargingProfileId:      1,
		StackLevel:             0,
		ChargingProfilePurpose: "TxDefaultProfile",
		ChargingProfileKind:    "Recurring",
		RecurrencyKind:         &recurrency,
		ValidFrom:              &validFrom,
		ChargingSchedule: st.ChargingScheduleInput{
			ChargingRateUnit: "A",
			ChargingSchedulePeriod: []st.ChargingSchedulePeriodInput{
				{StartPeriod: 0, Limit: "32"},
				{StartPeriod: 28800, Limit: "16"},
			},
		},
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(profile.ChargingProfileId().String())
	fmt.Println(profile.ChargingProfilePurpose().String())
	fmt.Println(profile.ChargingProfileKind().String())
	fmt.Println(profile.RecurrencyKind().String())
	// Output:
	// 1
	// TxDefaultProfile
	// Recurring
	// Daily
}

func ExampleNewChargingProfile_txProfile() {
	txId := 42

	profile, err := st.NewChargingProfile(st.ChargingProfileInput{
		ChargingProfileId:      10,
		TransactionId:          &txId,
		StackLevel:             1,
		ChargingProfilePurpose: "TxProfile",
		ChargingProfileKind:    "Relative",
		ChargingSchedule: st.ChargingScheduleInput{
			ChargingRateUnit: "W",
			ChargingSchedulePeriod: []st.ChargingSchedulePeriodInput{
				{StartPeriod: 0, Limit: "11000"},
			},
		},
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(profile.TransactionId().String())
	fmt.Println(profile.ChargingProfilePurpose().String())
	// Output:
	// 42
	// TxProfile
}

// ExampleNewChargingProfile_recurrencyKindOnlyWithRecurring shows the rule
// from OCPP 1.6 section 7.8 (errata 3.56): recurrencyKind SHALL only be used
// when chargingProfileKind is Recurring.
func ExampleNewChargingProfile_recurrencyKindOnlyWithRecurring() {
	recurrency := "Daily"

	_, err := st.NewChargingProfile(st.ChargingProfileInput{
		ChargingProfileId:      2,
		StackLevel:             0,
		ChargingProfilePurpose: "TxDefaultProfile",
		ChargingProfileKind:    "Absolute",
		RecurrencyKind:         &recurrency,
		ChargingSchedule: st.ChargingScheduleInput{
			ChargingRateUnit: "A",
			ChargingSchedulePeriod: []st.ChargingSchedulePeriodInput{
				{StartPeriod: 0, Limit: "32"},
			},
		},
	})
	fmt.Println(errors.Is(err, st.ErrInvalidValue))
	fmt.Println(err)
	// Output:
	// true
	// recurrencyKind: invalid value (5 bytes): SHALL only be used when chargingProfileKind is Recurring (errata 3.56) (RecurrencyKindType, OCPP 1.6 section 7.8)
}
