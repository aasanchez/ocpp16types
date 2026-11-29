package ocpp16types_test

import (
	"fmt"
	"math"

	st "github.com/aasanchez/ocpp16types"
)

const (
	exampleIntegerValue    = 42
	exampleIntegerNegative = -42
)

func ExampleNewInteger() {
	num, err := st.NewInteger(exampleIntegerValue)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(num.String())
	// Output:
	// 42
}

// ExampleNewInteger_negative shows that Integer accepts negative values.
// Chapter 7 states no range for integer, so a field such as duration (7.13)
// can hold a negative value. Fields with a stated rule, such as
// stackLevel >= 0 (7.8), check it themselves.
func ExampleNewInteger_negative() {
	num, err := st.NewInteger(exampleIntegerNegative)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(num.Value())
	// Output:
	// -42
}

// ExampleNewInteger_invalid shows the error for a value that does not fit in
// a signed 32-bit integer.
func ExampleNewInteger_invalid() {
	_, err := st.NewInteger(math.MaxInt32 + 1)
	if err != nil {
		fmt.Println(err)

		return
	}
	// Output:
	// invalid value "2147483648": a signed 32-bit integer, -2147483648 to 2147483647 (xs:int in the OCPP 1.6 SOAP schema) (integer)
}
