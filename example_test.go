//go:build !functional && !integration

package ocpp16types_test

import (
	"errors"
	"fmt"

	types "github.com/evcorehq/ocpp16types"
)

// Example shows the pattern that every type follows: build each field
// with its own constructor, then the class, and read a failure as a
// *ValidationError that cites the spec section.
func Example() {
	// Values that arrive from the other party, for example in an
	// Authorize.conf message.
	status, err := types.ParseAuthorizationStatus("Accepted")
	if err != nil {
		fmt.Println(err)

		return
	}

	expiry, err := types.NewDateTime("2026-12-31T23:59:59+01:00")
	if err != nil {
		fmt.Println(err)

		return
	}

	info, err := types.NewIdTagInfo(types.IdTagInfoFields{
		ExpiryDate:  &expiry,
		ParentIdTag: nil,
		Status:      status,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(info)

	// A value that breaks a rule returns a *ValidationError.
	_, err = types.ParseAuthorizationStatus("accepted")
	if validationErr, ok := errors.AsType[*types.ValidationError](err); ok {
		fmt.Println(validationErr.Type, validationErr.Section)
		fmt.Println(errors.Is(err, types.ErrInvalidValue))
	}
	// Output:
	// IdTagInfo{expiryDate: 2026-12-31T22:59:59Z, status: Accepted}
	// AuthorizationStatus 7.2
	// true
}
