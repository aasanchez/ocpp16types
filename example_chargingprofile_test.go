//go:build !functional && !integration

package ocpp16types_test

import (
	"errors"
	"fmt"

	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewChargingProfile reuses one validated ChargingSchedule in two
// profiles. The schedule is not built again.
func ExampleNewChargingProfile() {
	limit, err := types.NewDecimal("11000")
	if err != nil {
		fmt.Println(err)

		return
	}

	period, err := types.NewChargingSchedulePeriod(
		types.ChargingSchedulePeriodFields{
			StartPeriod:  types.Integer{}, // the first period starts at 0
			Limit:        limit,
			NumberPhases: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	schedule, err := types.NewChargingSchedule(types.ChargingScheduleFields{
		Duration:               nil,
		StartSchedule:          nil,
		ChargingRateUnit:       types.ChargingRateUnitTypeW,
		ChargingSchedulePeriod: []types.ChargingSchedulePeriod{period},
		MinChargingRate:        nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	purpose := types.ChargingProfilePurposeTypeTxDefaultProfile

	const firstId, secondId = 1, 2

	for _, id := range []int{firstId, secondId} {
		profileId, err := types.NewInteger(id)
		if err != nil {
			fmt.Println(err)

			return
		}

		profile, err := types.NewChargingProfile(types.ChargingProfileFields{
			ChargingProfileId:      profileId,
			TransactionId:          nil,
			StackLevel:             types.Integer{},
			ChargingProfilePurpose: purpose,
			ChargingProfileKind:    types.ChargingProfileKindTypeRelative,
			RecurrencyKind:         nil,
			ValidFrom:              nil,
			ValidTo:                nil,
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
	limit, err := types.NewDecimal("32")
	if err != nil {
		fmt.Println(err)

		return
	}

	period, err := types.NewChargingSchedulePeriod(
		types.ChargingSchedulePeriodFields{
			StartPeriod:  types.Integer{}, // the first period starts at 0
			Limit:        limit,
			NumberPhases: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	schedule, err := types.NewChargingSchedule(types.ChargingScheduleFields{
		Duration:               nil,
		StartSchedule:          nil,
		ChargingRateUnit:       types.ChargingRateUnitTypeA,
		ChargingSchedulePeriod: []types.ChargingSchedulePeriod{period},
		MinChargingRate:        nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	recurrency := types.RecurrencyKindTypeDaily

	purpose := types.ChargingProfilePurposeTypeTxDefaultProfile

	_, err = types.NewChargingProfile(types.ChargingProfileFields{
		ChargingProfileId:      types.Integer{},
		TransactionId:          nil,
		StackLevel:             types.Integer{},
		ChargingProfilePurpose: purpose,
		ChargingProfileKind:    types.ChargingProfileKindTypeAbsolute,
		RecurrencyKind:         &recurrency,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule:       schedule,
	})
	fmt.Println(err)
	// Output:
	// recurrencyKind: invalid value (5 bytes): SHALL only be used when the field: recurrencyKind is set to: Recurring. [errata v4.0 item 3.56; the field meant is chargingProfileKind] (RecurrencyKindType, OCPP 1.6 section 7.8)
}

// ExampleNewChargingProfile_zeroSchedule shows that a ChargingSchedule that
// no constructor built is rejected: its required fields are empty.
func ExampleNewChargingProfile_zeroSchedule() {
	purpose := types.ChargingProfilePurposeTypeTxDefaultProfile

	_, err := types.NewChargingProfile(types.ChargingProfileFields{
		ChargingProfileId:      types.Integer{},
		TransactionId:          nil,
		StackLevel:             types.Integer{},
		ChargingProfilePurpose: purpose,
		ChargingProfileKind:    types.ChargingProfileKindTypeRelative,
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule:       types.ChargingSchedule{},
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
	limit, err := types.NewDecimal("32")
	if err != nil {
		fmt.Println(err)

		return
	}

	period, err := types.NewChargingSchedulePeriod(
		types.ChargingSchedulePeriodFields{
			StartPeriod:  types.Integer{},
			Limit:        limit,
			NumberPhases: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	schedule, err := types.NewChargingSchedule(types.ChargingScheduleFields{
		Duration:               nil,
		StartSchedule:          nil,
		ChargingRateUnit:       types.ChargingRateUnitTypeA,
		ChargingSchedulePeriod: []types.ChargingSchedulePeriod{period},
		MinChargingRate:        nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	empty := types.RecurrencyKindType("")

	purpose := types.ChargingProfilePurposeTypeTxDefaultProfile

	_, err = types.NewChargingProfile(types.ChargingProfileFields{
		ChargingProfileId:      types.Integer{},
		TransactionId:          nil,
		StackLevel:             types.Integer{},
		ChargingProfilePurpose: purpose,
		ChargingProfileKind:    types.ChargingProfileKindTypeAbsolute,
		RecurrencyKind:         &empty,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule:       schedule,
	})
	fmt.Println(
		len(types.ValidationErrors(err)),
		errors.Is(err, types.ErrEmptyValue),
	)
	// Output:
	// 1 true
}
