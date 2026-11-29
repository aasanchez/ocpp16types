package ocpp16types_test

import (
	"errors"
	"fmt"
	"strings"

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
	// invalid value (3 bytes): decimal notation: an optional sign, digits, and an optional decimal point followed by digits (decimal)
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

func ExampleDecimal_Float64() {
	limit, err := st.NewDecimal("16.5")
	if err != nil {
		fmt.Println(err)

		return
	}

	value, err := limit.Float64()
	fmt.Println(value, err)

	huge, err := st.NewDecimal("1" + strings.Repeat("0", 400))
	if err != nil {
		fmt.Println(err)

		return
	}

	_, err = huge.Float64()
	fmt.Println(errors.Is(err, st.ErrInvalidValue))
	// Output:
	// 16.5 <nil>
	// true
}
