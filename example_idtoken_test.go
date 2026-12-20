//go:build !functional && !integration

package ocpp16types_test

import (
	"fmt"

	types "github.com/evcorehq/ocpp16types"
)

func ExampleNewIdToken() {
	cistr, err := types.NewCiString20Type("RFID-TAG-123")
	if err != nil {
		fmt.Println(err)

		return
	}

	token := types.NewIdToken(cistr)
	fmt.Println(token.String())
	// Output:
	// RFID-TAG-123
}

func ExampleIdToken_Value() {
	cistr, err := types.NewCiString20Type("rfid-Tag-123")
	if err != nil {
		fmt.Println(err)

		return
	}

	// Value returns the spec type, CiString20Type (7.28). Its Value
	// returns the Go string, with the case as received.
	value := types.NewIdToken(cistr).Value()
	fmt.Printf("%T %s\n", value, value.Value())
	// Output:
	// ocpp16types.CiString20Type rfid-Tag-123
}

func ExampleIdToken_Equal() {
	// Section 7.28: an IdToken "is a case insensitive string". A Central
	// System that looks up an idTag must match it in any case.
	stored, err := types.NewCiString20Type("RFID-TAG-123")
	if err != nil {
		fmt.Println(err)

		return
	}

	received, err := types.NewCiString20Type("rfid-tag-123")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(types.NewIdToken(stored).Equal(types.NewIdToken(received)))
	// Output:
	// true
}
