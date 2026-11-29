package ocpp16types_test

import (
	"errors"
	"fmt"
	"strings"

	types "github.com/aasanchez/ocpp16types"
)

func ExampleNewDecimal() {
	limit, err := types.NewDecimal("8.10")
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
	_, err := types.NewDecimal("1e3")
	if err != nil {
		fmt.Println(err)

		return
	}
	// Output:
	// invalid value (3 bytes): decimal notation: an optional sign, then digits with an optional decimal point and at least one digit (decimal)
}

func ExampleDecimal_Float64() {
	limit, err := types.NewDecimal("16.5")
	if err != nil {
		fmt.Println(err)

		return
	}

	value, err := limit.Float64()
	fmt.Println(value, err)

	huge, err := types.NewDecimal("1" + strings.Repeat("0", 400))
	if err != nil {
		fmt.Println(err)

		return
	}

	_, err = huge.Float64()
	fmt.Println(errors.Is(err, types.ErrInvalidValue))
	// Output:
	// 16.5 <nil>
	// true
}
