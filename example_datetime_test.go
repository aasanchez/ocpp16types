package ocpp16types_test

import (
	"fmt"

	st "github.com/aasanchez/ocpp16types"
)

func ExampleNewDateTime() {
	dateTime, err := st.NewDateTime("2024-01-15T10:30:00Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(dateTime.String())
	// Output:
	// 2024-01-15T10:30:00Z
}

// ExampleNewDateTime_offset shows that a time zone offset is accepted
// (OCPP 1.6 section 3.15) and the value is stored in UTC.
func ExampleNewDateTime_offset() {
	dateTime, err := st.NewDateTime("2024-01-15T15:30:00+05:00")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(dateTime.String())
	// Output:
	// 2024-01-15T10:30:00Z
}

func ExampleNewDateTime_invalid() {
	_, err := st.NewDateTime("not-a-date")
	if err != nil {
		fmt.Println("Error: cannot parse date")

		return
	}
	// Output:
	// Error: cannot parse date
}
