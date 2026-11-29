package ocpp16types_test

import (
	"errors"
	"fmt"

	st "github.com/aasanchez/ocpp16types"
)

// ExampleValidationError shows how to use errors.AsType to read the field, the OCPP type, the
// rejected value, the rule and the spec section of a validation error.
func ExampleValidationError() {
	_, err := st.NewChargingSchedulePeriod(st.ChargingSchedulePeriodInput{
		StartPeriod:  0,
		Limit:        "8.15",
		NumberPhases: nil,
	})

	if validationErr, ok := errors.AsType[*st.ValidationError](err); ok {
		fmt.Println("Field:  ", validationErr.Field)
		fmt.Println("Type:   ", validationErr.Type)
		fmt.Println("Value:  ", validationErr.Value)
		fmt.Println("Rule:   ", validationErr.Rule)
		fmt.Println("Section:", validationErr.Section)
	}

	fmt.Println(errors.Is(err, st.ErrInvalidValue))
	// Output:
	// Field:   limit
	// Type:    decimal
	// Value:   8.15
	// Rule:    Accepts at most one digit fraction (e.g. 8.1)
	// Section: 7.14
	// true
}

// ExampleValidationErrors shows how to list every rule that a ChargingProfile
// breaks. NewChargingProfile checks all fields and joins the errors.
func ExampleValidationErrors() {
	_, err := st.NewChargingProfile(st.ChargingProfileInput{
		ChargingProfileId:      1,
		TransactionId:          nil,
		StackLevel:             -1,
		ChargingProfilePurpose: "TxProfile",
		ChargingProfileKind:    "Absolute",
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule: st.ChargingScheduleInput{
			Duration:         nil,
			ChargingRateUnit: "kW",
			ChargingSchedulePeriod: []st.ChargingSchedulePeriodInput{
				{StartPeriod: 0, Limit: "8.15", NumberPhases: nil},
			},
			MinChargingRate: nil,
			StartSchedule:   nil,
		},
	})

	for _, validationErr := range st.ValidationErrors(err) {
		fmt.Printf("%s (section %s)\n", validationErr.Field, validationErr.Section)
	}
	// Output:
	// stackLevel (section 7.8)
	// chargingSchedule.chargingRateUnit (section 7.12)
	// chargingSchedule.chargingSchedulePeriod[0].limit (section 7.14)
}
