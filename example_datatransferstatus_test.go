//go:build !functional && !integration

package ocpp16types_test

import (
	"fmt"

	types "github.com/evcorehq/ocpp16types"
)

func ExampleDataTransferStatus_IsValid() {
	// Section 7.23 defines "UnknownVendorId". The shorter "UnknownVendor"
	// is not a valid value.
	fmt.Println(types.DataTransferStatus("UnknownVendorId").IsValid())
	fmt.Println(types.DataTransferStatus("UnknownVendor").IsValid())
	// Output:
	// true
	// false
}

func ExampleDataTransferStatus_String() {
	status := types.DataTransferStatusUnknownVendorId
	fmt.Println(status.String())
	// Output:
	// UnknownVendorId
}
