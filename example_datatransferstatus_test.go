package ocpp16types_test

import (
	"fmt"

	st "github.com/aasanchez/ocpp16types"
)

func ExampleDataTransferStatus_IsValid() {
	// Section 7.23 defines "UnknownVendorId". The shorter "UnknownVendor"
	// is not a valid value.
	fmt.Println(st.DataTransferStatus("UnknownVendorId").IsValid())
	fmt.Println(st.DataTransferStatus("UnknownVendor").IsValid())
	// Output:
	// true
	// false
}

func ExampleDataTransferStatus_String() {
	status := st.DataTransferStatusUnknownVendorId
	fmt.Println(status.String())
	// Output:
	// UnknownVendorId
}
