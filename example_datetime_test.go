package ocpp16types_test

import (
	"fmt"
	"time"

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

// ExampleNewDateTime_strict shows that NewDateTime checks the exact
// RFC 3339 shape: every field has its full number of digits.
func ExampleNewDateTime_strict() {
	_, err := st.NewDateTime("2024-01-15T1:30:00Z")
	fmt.Println(err != nil)
	// Output:
	// true
}

// ExampleNewDateTime_leapSecond shows that a leap second is stored as the
// next second, because time.Time has no leap seconds.
func ExampleNewDateTime_leapSecond() {
	dateTime, err := st.NewDateTime("2016-12-31T23:59:60Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(dateTime.String())
	// Output:
	// 2017-01-01T00:00:00Z
}

// ExampleNewDateTimeFromTime creates a DateTime from a time.Time, without
// formatting and parsing it.
func ExampleNewDateTimeFromTime() {
	zone := time.FixedZone("UTC+5", 5*60*60)

	dateTime, err := st.NewDateTimeFromTime(
		time.Date(2024, 1, 15, 15, 30, 0, 0, zone),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(dateTime.String())
	// Output:
	// 2024-01-15T10:30:00Z
}
