package ocpp16types_test

import (
	"errors"
	"fmt"

	st "github.com/aasanchez/ocpp16types"
)

// ExampleValidationError shows how to use errors.AsType to read the field, the OCPP type, the
// rejected value, the rule and the spec section of a validation error.
func ExampleValidationError() {
	limit, err := st.NewDecimal("8.15")
	if err != nil {
		fmt.Println(err)

		return
	}

	_, err = st.NewChargingSchedulePeriod(st.ChargingSchedulePeriodFields{
		StartPeriod: st.Integer{},
		Limit:       limit,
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
	// Rule:    Accepts at most one digit fraction (e.g. 8.1).
	// Section: 7.14
	// true
}

// ExampleValidationErrors shows how to list every rule that a ChargingProfile
// breaks. NewChargingProfile checks all its rules and joins the errors.
func ExampleValidationErrors() {
	stackLevel, err := st.NewInteger(-1)
	if err != nil {
		fmt.Println(err)

		return
	}

	transactionId, err := st.NewInteger(42)
	if err != nil {
		fmt.Println(err)

		return
	}

	_, err = st.NewChargingProfile(st.ChargingProfileFields{
		ChargingProfileId:      st.Integer{},
		TransactionId:          &transactionId,
		StackLevel:             stackLevel,
		ChargingProfilePurpose: st.ChargingProfilePurposeTypeTxDefaultProfile,
		ChargingProfileKind:    st.ChargingProfileKindType("Bogus"),
		ChargingSchedule:       st.ChargingSchedule{},
	})

	for _, validationErr := range st.ValidationErrors(err) {
		fmt.Printf("%s (section %s)\n", validationErr.Field, validationErr.Section)
	}
	// Output:
	// stackLevel (section 7.8)
	// chargingProfileKind (section 7.9)
	// chargingSchedule.chargingRateUnit (section 7.13)
	// chargingSchedule.chargingSchedulePeriod (section 7.13)
	// transactionId (section 7.8)
}
