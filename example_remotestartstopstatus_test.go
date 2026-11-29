package ocpp16types_test

import (
	"fmt"

	st "github.com/aasanchez/ocpp16types"
)

// RemoteStartTransaction.conf and RemoteStopTransaction.conf both use
// RemoteStartStopStatus for their status field (sections 6.34, 6.36, 7.39).
func ExampleRemoteStartStopStatus_IsValid() {
	fmt.Println(st.RemoteStartStopStatusAccepted.IsValid())
	fmt.Println(st.RemoteStartStopStatusRejected.IsValid())
	fmt.Println(st.RemoteStartStopStatus("Unknown").IsValid())
	// Output:
	// true
	// true
	// false
}

func ExampleRemoteStartStopStatus_String() {
	fmt.Println(st.RemoteStartStopStatusAccepted.String())
	fmt.Println(st.RemoteStartStopStatusRejected.String())
	// Output:
	// Accepted
	// Rejected
}
