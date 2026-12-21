//go:build !functional && !integration

package ocpp16types_test

import (
	"fmt"

	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewCiString20Type builds an idTag of the maximum length: the 20
// hexadecimal characters of a 10-byte RFID card UID. idTag is an IdToken,
// whose field type is CiString20Type (section 7.28).
func ExampleNewCiString20Type() {
	cistr, err := types.NewCiString20Type("04E91A2B3C4D5E6F7A8B")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(cistr.Value())
	// Output:
	// 04E91A2B3C4D5E6F7A8B
}

// ExampleNewCiString20Type_invalid shows that a value of 21 characters is
// too long for a CiString20Type. The error text gives the length, not the
// value, because an idTag is an RFID token.
func ExampleNewCiString20Type_invalid() {
	_, err := types.NewCiString20Type("04E91A2B3C4D5E6F7A8B9")
	if err != nil {
		fmt.Println(err)

		return
	}
	// Output:
	// invalid value (21 bytes): a case insensitive string with a maximum length of 20 characters. [errata v4.0 item 3.58] (CiString20Type, OCPP 1.6 section 7.15)
}

func ExampleNewCiString20Type_empty() {
	// The length is a maximum, not a required length (errata 3.58), so an
	// empty CiString20Type is valid.
	cistr, err := types.NewCiString20Type("")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Printf("%q\n", cistr.Value())
	// Output:
	// ""
}

func ExampleNewCiString20Type_nonPrintable() {
	// Section 2.2: "Only printable ASCII allowed".
	_, err := types.NewCiString20Type("RFID\tTAG")
	if err != nil {
		fmt.Println(err)

		return
	}
	// Output:
	// invalid value (8 bytes): only printable ASCII allowed (CiString20Type, OCPP 1.6 section 2.2)
}

func ExampleCiString20Type_Equal() {
	// Section 2.2 defines CiString as "Case Insensitive String", so Equal
	// ignores the case of the letters. Value keeps the case as received.
	upper, err := types.NewCiString20Type("RFID-ABC123")
	if err != nil {
		fmt.Println(err)

		return
	}

	lower, err := types.NewCiString20Type("rfid-abc123")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(upper.Equal(lower))
	fmt.Println(upper == lower)
	fmt.Println(upper.Value(), lower.Value())
	// Output:
	// true
	// false
	// RFID-ABC123 rfid-abc123
}
