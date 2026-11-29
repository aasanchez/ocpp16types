package ocpp16types_test

import (
	"fmt"

	st "github.com/aasanchez/ocpp16types"
)

func ExampleNewDecimal() {
	limit, err := st.NewDecimal("8.10")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(limit.String())
	fmt.Println(limit.FractionDigits())
	// Output:
	// 8.1
	// 1
}

func ExampleNewDecimal_invalid() {
	_, err := st.NewDecimal("1e3")
	if err != nil {
		fmt.Println(err)

		return
	}
	// Output:
	// NewDecimal: value: invalid value: "1e3" is not a decimal number
}

func ExampleNewDecimalFromFloat64() {
	typed, err := st.NewDecimalFromFloat64(8.1)
	if err != nil {
		fmt.Println(err)

		return
	}

	tenth, fifth := 0.1, 0.2

	computed, err := st.NewDecimalFromFloat64(tenth + fifth)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(typed.String(), typed.FractionDigits())
	fmt.Println(computed.String(), computed.FractionDigits())
	// Output:
	// 8.1 1
	// 0.30000000000000004 17
}
