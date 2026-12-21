//go:build !functional && !integration

package ocpp16types_test

import (
	"fmt"

	types "github.com/evcorehq/ocpp16types"
)

// RemoteStartTransaction.conf and RemoteStopTransaction.conf both use
// RemoteStartStopStatus for their status field (sections 6.34, 6.36, 7.39).
func ExampleRemoteStartStopStatus_IsValid() {
	fmt.Println(types.RemoteStartStopStatusAccepted.IsValid())
	fmt.Println(types.RemoteStartStopStatusRejected.IsValid())
	fmt.Println(types.RemoteStartStopStatus("Unknown").IsValid())
	// Output:
	// true
	// true
	// false
}

func ExampleRemoteStartStopStatus_String() {
	fmt.Println(types.RemoteStartStopStatusAccepted.String())
	fmt.Println(types.RemoteStartStopStatusRejected.String())
	// Output:
	// Accepted
	// Rejected
}
