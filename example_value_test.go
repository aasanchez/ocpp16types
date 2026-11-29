package ocpp16types_test

import (
	"fmt"

	st "github.com/aasanchez/ocpp16types"
)

// The examples in this file show the rule for Value: it returns the value in
// its spec type. A primitive spec type returns a Go value (string, int32,
// time.Time). A type defined on another spec type returns that type.

func ExampleCiString20Type_Value() {
	cistr, err := st.NewCiString20Type("RFID-Tag-123")
	if err != nil {
		fmt.Println(err)

		return
	}

	value := cistr.Value()
	fmt.Printf("%T %s\n", value, value)
	// Output:
	// string RFID-Tag-123
}

func ExampleCiString25Type_Value() {
	cistr, err := st.NewCiString25Type("ExampleVendor")
	if err != nil {
		fmt.Println(err)

		return
	}

	value := cistr.Value()
	fmt.Printf("%T %s\n", value, value)
	// Output:
	// string ExampleVendor
}

func ExampleCiString50Type_Value() {
	cistr, err := st.NewCiString50Type("HeartbeatInterval")
	if err != nil {
		fmt.Println(err)

		return
	}

	value := cistr.Value()
	fmt.Printf("%T %s\n", value, value)
	// Output:
	// string HeartbeatInterval
}

func ExampleCiString255Type_Value() {
	cistr, err := st.NewCiString255Type("https://example.com/firmware.bin")
	if err != nil {
		fmt.Println(err)

		return
	}

	value := cistr.Value()
	fmt.Printf("%T %s\n", value, value)
	// Output:
	// string https://example.com/firmware.bin
}

func ExampleCiString500Type_Value() {
	cistr, err := st.NewCiString500Type("300")
	if err != nil {
		fmt.Println(err)

		return
	}

	value := cistr.Value()
	fmt.Printf("%T %s\n", value, value)
	// Output:
	// string 300
}

func ExampleInteger_Value() {
	integer, err := st.NewInteger(300)
	if err != nil {
		fmt.Println(err)

		return
	}

	value := integer.Value()
	fmt.Printf("%T %d\n", value, value)
	// Output:
	// int32 300
}

func ExampleDateTime_Value() {
	// Section 3.15: the receiver handles any offset. Value returns the same
	// point in time as a time.Time in UTC.
	dateTime, err := st.NewDateTime("2024-01-15T11:30:00+01:00")
	if err != nil {
		fmt.Println(err)

		return
	}

	value := dateTime.Value()
	fmt.Printf("%T %s\n", value, value)
	// Output:
	// time.Time 2024-01-15 10:30:00 +0000 UTC
}

// ExampleKeyValue_Value shows that Value is the accessor of the spec field
// value (section 7.29). It returns *CiString500Type, or nil when the field
// is absent: "If key is known but not set, this field may be absent."
func ExampleKeyValue_Value() {
	key, err := st.NewCiString50Type("HeartbeatInterval")
	if err != nil {
		fmt.Println(err)

		return
	}

	setting, err := st.NewCiString500Type("300")
	if err != nil {
		fmt.Println(err)

		return
	}

	set := st.NewKeyValue(st.KeyValueFields{Key: key, Value: &setting})
	notSet := st.NewKeyValue(st.KeyValueFields{Key: key})

	fmt.Printf("%T %s\n", set.Value(), set.Value().Value())
	fmt.Println(notSet.Value() == nil)
	// Output:
	// *ocpp16types.CiString500Type 300
	// true
}

// ExampleSampledValue_Value shows that Value is the accessor of the spec
// field value (section 7.43). Its field type is String (section 2.2), so it
// returns a Go string.
func ExampleSampledValue_Value() {
	sampledValue, err := st.NewSampledValue(st.SampledValueFields{
		Value: "12.5",
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	value := sampledValue.Value()
	fmt.Printf("%T %s\n", value, value)
	// Output:
	// string 12.5
}
