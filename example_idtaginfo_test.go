//go:build !functional && !integration

package ocpp16types_test

import (
	"fmt"

	types "github.com/evcorehq/ocpp16types"
)

func ExampleNewIdTagInfo() {
	info, err := types.NewIdTagInfo(types.IdTagInfoFields{
		ExpiryDate:  nil,
		ParentIdTag: nil,
		Status:      types.AuthorizationStatusAccepted,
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
	_, err := types.NewIdTagInfo(types.IdTagInfoFields{
		ExpiryDate:  nil,
		ParentIdTag: nil,
		Status:      types.AuthorizationStatus("Bogus"),
	})
	if err != nil {
		fmt.Println(err)

		return
	}
	// Output:
	// status: invalid value (5 bytes): not a value of the AuthorizationStatus enumeration (AuthorizationStatus, OCPP 1.6 section 7.2)
}

// ExampleIdTagInfo_ExpiryDate shows how to read an optional field. The
// accessor returns nil when the field is absent, so check for nil before
// you read the value.
func ExampleIdTagInfo_ExpiryDate() {
	expiry, err := types.NewDateTime("2026-12-31T23:59:59Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	withExpiry, err := types.NewIdTagInfo(types.IdTagInfoFields{
		ExpiryDate:  &expiry,
		ParentIdTag: nil,
		Status:      types.AuthorizationStatusAccepted,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	withoutExpiry, err := types.NewIdTagInfo(types.IdTagInfoFields{
		ExpiryDate:  nil,
		ParentIdTag: nil,
		Status:      types.AuthorizationStatusAccepted,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, info := range []types.IdTagInfo{withExpiry, withoutExpiry} {
		if expiryDate := info.ExpiryDate(); expiryDate != nil {
			fmt.Println("expires at", expiryDate.String())
		} else {
			// Section 7.27: "If expiryDate is not given, the status has
			// no end date."
			fmt.Println("no end date")
		}
	}
	// Output:
	// expires at 2026-12-31T23:59:59Z
	// no end date
}
