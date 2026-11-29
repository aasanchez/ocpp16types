package ocpp16types_test

import (
	"fmt"
	"strings"

	st "github.com/aasanchez/ocpp16types"
)

const (
	ciString20MaxLen  = 20
	ciString20OverLen = 21
)

func ExampleNewCiString20Type() {
	input := strings.Repeat("A", ciString20MaxLen)

	cistr, err := st.NewCiString20Type(input)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(cistr.Value())
	// Output:
	// AAAAAAAAAAAAAAAAAAAA
}

func ExampleNewCiString20Type_invalid() {
	input := strings.Repeat("B", ciString20OverLen)

	_, err := st.NewCiString20Type(input)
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
	cistr, err := st.NewCiString20Type("")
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
	_, err := st.NewCiString20Type("RFID\tTAG")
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
	upper, err := st.NewCiString20Type("RFID-ABC123")
	if err != nil {
		fmt.Println(err)

		return
	}

	lower, err := st.NewCiString20Type("rfid-abc123")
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
