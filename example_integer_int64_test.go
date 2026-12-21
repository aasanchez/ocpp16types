//go:build !functional && !integration && !(386 || arm || mips || mipsle)

package ocpp16types_test

import (
	"fmt"
	"math"

	types "github.com/evcorehq/ocpp16types"
)

// An int outside the signed 32-bit range exists only where int has 64
// bits, so this file does not build for the 32-bit GOARCH values.

// ExampleNewInteger_invalid shows the error for a value that does not fit in
// a signed 32-bit integer.
func ExampleNewInteger_invalid() {
	const aboveInt32 = math.MaxInt32 + 1

	_, err := types.NewInteger(aboveInt32)
	if err != nil {
		fmt.Println(err)

		return
	}
	// Output:
	// invalid value (10 bytes): package limit: a signed 32-bit integer, -2147483648 to 2147483647 (xs:int in the OCPP 1.6 SOAP schema) (integer)
}
