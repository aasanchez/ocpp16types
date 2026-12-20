//go:build !functional && !integration

package ocpp16types_test

import (
	"fmt"

	types "github.com/evcorehq/ocpp16types"
)

func ExampleAuthorizationStatus_IsValid() {
	status := types.AuthorizationStatusAccepted
	fmt.Println(status.IsValid())
	// Output:
	// true
}

func ExampleAuthorizationStatus_String() {
	status := types.AuthorizationStatusAccepted
	fmt.Println(status.String())
	// Output:
	// Accepted
}
