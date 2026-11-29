package ocpp16types_test

import (
	"errors"
	"fmt"

	st "github.com/aasanchez/ocpp16types"
)

// ExampleNewChargingProfile reuses one validated ChargingSchedule in two
// profiles. The schedule is not built again.
func ExampleNewChargingProfile() {
	limit, err := st.NewDecimal("11000")
	if err != nil {
		fmt.Println(err)

		return
	}

	period, err := st.NewChargingSchedulePeriod(st.ChargingSchedulePeriodFields{
		StartPeriod: st.Integer{}, // the first period starts at 0 (7.13)
		Limit:       limit,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	schedule, err := st.NewChargingSchedule(st.ChargingScheduleFields{
		ChargingRateUnit:       st.ChargingRateUnitTypeW,
		ChargingSchedulePeriod: []st.ChargingSchedulePeriod{period},
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, id := range []int{1, 2} {
		profileId, err := st.NewInteger(id)
		if err != nil {
			fmt.Println(err)

			return
		}

		profile, err := st.NewChargingProfile(st.ChargingProfileFields{
			ChargingProfileId:      profileId,
			StackLevel:             st.Integer{},
			ChargingProfilePurpose: st.ChargingProfilePurposeTypeTxDefaultProfile,
			ChargingProfileKind:    st.ChargingProfileKindTypeRelative,
			ChargingSchedule:       schedule,
		})
		if err != nil {
			fmt.Println(err)

			return
		}

		fmt.Println(profile)
	}
	// Output:
	// ChargingProfile{chargingProfileId: 1, stackLevel: 0, chargingProfilePurpose: TxDefaultProfile, chargingProfileKind: Relative, chargingSchedule: ChargingSchedule{chargingRateUnit: W, chargingSchedulePeriod: [1 item]}}
	// ChargingProfile{chargingProfileId: 2, stackLevel: 0, chargingProfilePurpose: TxDefaultProfile, chargingProfileKind: Relative, chargingSchedule: ChargingSchedule{chargingRateUnit: W, chargingSchedulePeriod: [1 item]}}
}

// ExampleNewChargingProfile_recurrencyKindOnlyWithRecurring shows the rule
// of section 7.8 (errata 3.56): recurrencyKind SHALL only be used when
// chargingProfileKind is Recurring.
func ExampleNewChargingProfile_recurrencyKindOnlyWithRecurring() {
	limit, err := st.NewDecimal("32")
	if err != nil {
		fmt.Println(err)

		return
	}

	period, err := st.NewChargingSchedulePeriod(st.ChargingSchedulePeriodFields{
		StartPeriod: st.Integer{}, // the first period starts at 0 (7.13)
		Limit:       limit,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	schedule, err := st.NewChargingSchedule(st.ChargingScheduleFields{
		ChargingRateUnit:       st.ChargingRateUnitTypeA,
		ChargingSchedulePeriod: []st.ChargingSchedulePeriod{period},
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	recurrency := st.RecurrencyKindTypeDaily

	_, err = st.NewChargingProfile(st.ChargingProfileFields{
		ChargingProfileId:      st.Integer{},
		StackLevel:             st.Integer{},
		ChargingProfilePurpose: st.ChargingProfilePurposeTypeTxDefaultProfile,
		ChargingProfileKind:    st.ChargingProfileKindTypeAbsolute,
		RecurrencyKind:         &recurrency,
		ChargingSchedule:       schedule,
	})
	fmt.Println(err)
	// Output:
	// recurrencyKind: invalid value (5 bytes): SHALL only be used when the field: recurrencyKind is set to: Recurring. [errata v4.0 item 3.56; the field meant is chargingProfileKind] (RecurrencyKindType, OCPP 1.6 section 7.8)
}

// ExampleNewChargingProfile_zeroSchedule shows that a ChargingSchedule that
// no constructor built is rejected: its required fields are empty.
func ExampleNewChargingProfile_zeroSchedule() {
	_, err := st.NewChargingProfile(st.ChargingProfileFields{
		ChargingProfileId:      st.Integer{},
		StackLevel:             st.Integer{},
		ChargingProfilePurpose: st.ChargingProfilePurposeTypeTxDefaultProfile,
		ChargingProfileKind:    st.ChargingProfileKindTypeRelative,
		ChargingSchedule:       st.ChargingSchedule{},
	})
	fmt.Println(err)
	// Output:
	// chargingSchedule.chargingRateUnit: value cannot be empty: the unit of measure Limit is expressed in (ChargingRateUnitType, OCPP 1.6 section 7.13)
	// chargingSchedule.chargingSchedulePeriod: value cannot be empty: list of ChargingSchedulePeriod elements defining maximum power or current usage over time. [cardinality 1..*] (ChargingSchedulePeriod, OCPP 1.6 section 7.13)
}

// ExampleNewChargingProfile_emptyRecurrencyKind shows that an empty
// RecurrencyKind gets one error only, which wraps ErrEmptyValue. The rule
// "recurrencyKind only with Recurring" does not run for an empty value,
// because the empty value already has its own error. In the same way, the
// rules that link fields do not run when ChargingProfilePurpose or
// ChargingProfileKind is empty or unknown.
func ExampleNewChargingProfile_emptyRecurrencyKind() {
	limit, err := st.NewDecimal("32")
	if err != nil {
		fmt.Println(err)

		return
	}

	period, err := st.NewChargingSchedulePeriod(st.ChargingSchedulePeriodFields{
		StartPeriod: st.Integer{},
		Limit:       limit,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	schedule, err := st.NewChargingSchedule(st.ChargingScheduleFields{
		ChargingRateUnit:       st.ChargingRateUnitTypeA,
		ChargingSchedulePeriod: []st.ChargingSchedulePeriod{period},
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	empty := st.RecurrencyKindType("")

	_, err = st.NewChargingProfile(st.ChargingProfileFields{
		ChargingProfileId:      st.Integer{},
		StackLevel:             st.Integer{},
		ChargingProfilePurpose: st.ChargingProfilePurposeTypeTxDefaultProfile,
		ChargingProfileKind:    st.ChargingProfileKindTypeAbsolute,
		RecurrencyKind:         &empty,
		ChargingSchedule:       schedule,
	})
	fmt.Println(len(st.ValidationErrors(err)), errors.Is(err, st.ErrEmptyValue))
	// Output:
	// 1 true
}
