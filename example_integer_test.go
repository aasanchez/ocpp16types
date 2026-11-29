package ocpp16types_test

import (
	"fmt"

	types "github.com/aasanchez/ocpp16types"
)

// ExampleNewInteger builds the duration of a one-hour charging schedule, in
// seconds (section 7.13).
func ExampleNewInteger() {
	num, err := types.NewInteger(3600)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(num.String())
	// Output:
	// 3600
}

// ExampleNewInteger_negative shows that Integer accepts negative values.
// Chapter 7 states no range for integer, so a field such as duration (7.13)
// can hold a negative value. Fields with a stated rule, such as
// stackLevel >= 0 (7.8), check it themselves.
func ExampleNewInteger_negative() {
	num, err := types.NewInteger(-42)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(num.Value())
	// Output:
	// -42
}
