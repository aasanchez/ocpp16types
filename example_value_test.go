//go:build !functional && !integration

package ocpp16types_test

import (
	"fmt"

	types "github.com/evcorehq/ocpp16types"
)

// The examples in this file show the rule for Value: it returns the value in
// its spec type. A primitive spec type returns a Go value (string, int32,
// time.Time). A type defined on another spec type returns that type.

// ExampleCiString20Type_Value reads an idTag. The field type of IdToken,
// and so of every idTag, is CiString20Type (section 7.28).
func ExampleCiString20Type_Value() {
	cistr, err := types.NewCiString20Type("RFID-Tag-123")
	if err != nil {
		fmt.Println(err)

		return
	}

	value := cistr.Value()
	fmt.Printf("%T %s\n", value, value)
	// Output:
	// string RFID-Tag-123
}

// ExampleCiString25Type_Value reads a serial number. chargePointSerialNumber
// in BootNotification.req is a CiString25Type (section 6.3).
func ExampleCiString25Type_Value() {
	cistr, err := types.NewCiString25Type("CP-SN-00123456")
	if err != nil {
		fmt.Println(err)

		return
	}

	value := cistr.Value()
	fmt.Printf("%T %s\n", value, value)
	// Output:
	// string CP-SN-00123456
}

// ExampleCiString50Type_Value reads a configuration key name. The key of a
// KeyValue is a CiString50Type (section 7.29).
func ExampleCiString50Type_Value() {
	cistr, err := types.NewCiString50Type("HeartbeatInterval")
	if err != nil {
		fmt.Println(err)

		return
	}

	value := cistr.Value()
	fmt.Printf("%T %s\n", value, value)
	// Output:
	// string HeartbeatInterval
}

// ExampleCiString255Type_Value reads a vendorId. vendorId in
// DataTransfer.req is a CiString255Type (section 6.15). A firmware or
// diagnostics location is not a CiString: its type is anyURI (sections
// 6.25 and 6.55).
func ExampleCiString255Type_Value() {
	cistr, err := types.NewCiString255Type("com.example.vendor")
	if err != nil {
		fmt.Println(err)

		return
	}

	value := cistr.Value()
	fmt.Printf("%T %s\n", value, value)
	// Output:
	// string com.example.vendor
}

// ExampleCiString500Type_Value reads a configuration value, such as the
// heartbeat interval in seconds. The value of a KeyValue is a
// CiString500Type (section 7.29).
func ExampleCiString500Type_Value() {
	cistr, err := types.NewCiString500Type("300")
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
	const interval = 300

	integer, err := types.NewInteger(interval)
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
	dateTime, err := types.NewDateTime("2024-01-15T11:30:00+01:00")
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
	key, err := types.NewCiString50Type("HeartbeatInterval")
	if err != nil {
		fmt.Println(err)

		return
	}

	setting, err := types.NewCiString500Type("300")
	if err != nil {
		fmt.Println(err)

		return
	}

	set := types.NewKeyValue(types.KeyValueFields{
		Key:      key,
		Readonly: false,
		Value:    &setting,
	})
	notSet := types.NewKeyValue(types.KeyValueFields{
		Key:      key,
		Readonly: false,
		Value:    nil,
	})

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
	sampledValue, err := types.NewSampledValue(types.SampledValueFields{
		Value:     "12.5",
		Context:   nil,
		Format:    nil,
		Measurand: nil,
		Phase:     nil,
		Location:  nil,
		Unit:      nil,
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
