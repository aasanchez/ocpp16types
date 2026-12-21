//go:build !functional && !integration

package ocpp16types_test

import (
	"errors"
	"fmt"
	"strings"

	st "github.com/evcorehq/ocpp16types"
)

// ExampleNewCiString40Type builds the serialNumber of a certificate: the
// serial number with decimal value 4095 is "FFF" (Security Whitepaper
// section 6.1).
func ExampleNewCiString40Type() {
	serial, err := st.NewCiString40Type("FFF")
	if err != nil {
		fmt.Println(err)

		return
	}

	lower, _ := st.NewCiString40Type("fff")

	fmt.Println(serial)
	fmt.Println(serial.Equal(lower))
	// Output:
	// FFF
	// true
}

// ExampleNewCiString128Type shows the error for a value longer than 128
// characters. The Section starts with "Security": the rule is in the
// Security Whitepaper.
func ExampleNewCiString128Type() {
	long := strings.Repeat("A", 129) //nolint:revive // One over 128.

	_, err := st.NewCiString128Type(long)

	if validationErr, ok := errors.AsType[*st.ValidationError](err); ok {
		fmt.Println(validationErr.Section)
	}

	fmt.Println(err)
	// Output:
	// Security 6.6
	// invalid value (129 bytes): generic case insensitive string of 128 characters (CiString128Type, OCPP 1.6 Security section 6.6)
}
