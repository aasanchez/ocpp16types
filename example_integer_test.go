package ocpp16types_test

import (
	"fmt"

	st "github.com/aasanchez/ocpp16types"
)

const (
	exampleIntegerValue    = 42
	exampleIntegerOverflow = 2147483648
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

func ExampleNewInteger_invalid() {
	_, err := st.NewInteger(exampleIntegerOverflow)
	if err != nil {
		fmt.Println(err)

		return
	}
	// Output:
	// NewInteger: value: invalid value: 2147483648 out of range (int32)
}
