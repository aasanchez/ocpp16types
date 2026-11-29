package ocpp16types_test

import (
	"fmt"

	st "github.com/aasanchez/ocpp16types"
)

func ExampleNewIdTagInfo() {
	info, err := st.NewIdTagInfo(st.IdTagInfoFields{
		Status: st.AuthorizationStatusAccepted,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(info.Status().String())
	// Output:
	// Accepted
}

func ExampleNewIdTagInfo_invalid() {
	_, err := st.NewIdTagInfo(st.IdTagInfoFields{
		Status: st.AuthorizationStatus("Bogus"),
	})
	if err != nil {
		fmt.Println(err)

		return
	}
	// Output:
	// status: invalid value (5 bytes): not a value of the AuthorizationStatus enumeration (AuthorizationStatus, OCPP 1.6 section 7.2)
}
