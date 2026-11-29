package ocpp16types_test

import (
	"fmt"

	st "github.com/aasanchez/ocpp16types"
)

func ExampleNewIdToken() {
	cistr, err := st.NewCiString20Type("RFID-TAG-123")
	if err != nil {
		fmt.Println(err)

		return
	}

	token := st.NewIdToken(cistr)
	fmt.Println(token.String())
	// Output:
	// RFID-TAG-123
}

func ExampleIdToken_Value() {
	cistr, err := st.NewCiString20Type("rfid-Tag-123")
	if err != nil {
		fmt.Println(err)

		return
	}

	// Value returns the spec type, CiString20Type (7.28). Its Value
	// returns the Go string, with the case as received.
	value := st.NewIdToken(cistr).Value()
	fmt.Printf("%T %s\n", value, value.Value())
	// Output:
	// ocpp16types.CiString20Type rfid-Tag-123
}

func ExampleIdToken_Equal() {
	// Section 7.28: an IdToken "is a case insensitive string". A Central
	// System that looks up an idTag must match it in any case.
	stored, err := st.NewCiString20Type("RFID-TAG-123")
	if err != nil {
		fmt.Println(err)

		return
	}

	received, err := st.NewCiString20Type("rfid-tag-123")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(st.NewIdToken(stored).Equal(st.NewIdToken(received)))
	// Output:
	// true
}
