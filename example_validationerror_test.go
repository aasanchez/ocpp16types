//go:build !functional && !integration

package ocpp16types_test

import (
	"errors"
	"fmt"

	types "github.com/evcorehq/ocpp16types"
)

// ExampleValidationError shows how to use errors.AsType to read the field, the
// OCPP type, the rejected value, the rule and the spec section of a validation
// error.
func ExampleValidationError() {
	limit, err := types.NewDecimal("8.15")
	if err != nil {
		fmt.Println(err)

		return
	}

	_, err = types.NewChargingSchedulePeriod(types.ChargingSchedulePeriodFields{
		StartPeriod:  types.Integer{},
		Limit:        limit,
		NumberPhases: nil,
	})

	if validationErr, ok := errors.AsType[*types.ValidationError](err); ok {
		fmt.Println("Field:  ", validationErr.Field)
		fmt.Println("Type:   ", validationErr.Type)
		fmt.Println("Value:  ", validationErr.Value)
		fmt.Println("Rule:   ", validationErr.Rule)
		fmt.Println("Section:", validationErr.Section)
	}

	fmt.Println(errors.Is(err, types.ErrInvalidValue))
	// Output:
	// Field:   limit
	// Type:    decimal
	// Value:   8.15
	// Rule:    Accepts at most one digit fraction (e.g. 8.1).
	// Section: 7.14
	// true
}

// ExampleValidationErrors shows how to list every rule that a ChargingProfile
// breaks. NewChargingProfile checks all its rules and joins the errors.
func ExampleValidationErrors() {
	const (
		negativeStackLevel = -1 // stackLevel is integer >=0 (section 7.8)
		transaction        = 42
	)

	stackLevel, err := types.NewInteger(negativeStackLevel)
	if err != nil {
		fmt.Println(err)

		return
	}

	transactionId, err := types.NewInteger(transaction)
	if err != nil {
		fmt.Println(err)

		return
	}

	purpose := types.ChargingProfilePurposeTypeTxDefaultProfile

	_, err = types.NewChargingProfile(types.ChargingProfileFields{
		ChargingProfileId:      types.Integer{},
		TransactionId:          &transactionId,
		StackLevel:             stackLevel,
		ChargingProfilePurpose: purpose,
		ChargingProfileKind:    types.ChargingProfileKindType("Bogus"),
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule:       types.ChargingSchedule{},
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Printf(
			"%s (section %s)\n",
			validationErr.Field,
			validationErr.Section,
		)
	}
	// Output:
	// stackLevel (section 7.8)
	// chargingProfileKind (section 7.9)
	// chargingSchedule.chargingRateUnit (section 7.13)
	// chargingSchedule.chargingSchedulePeriod (section 7.13)
	// transactionId (section 7.8)
}
