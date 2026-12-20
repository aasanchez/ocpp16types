//go:build !functional && !integration

package ocpp16types_test

import (
	"fmt"

	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewAuthorizationData builds an entry of the Local Authorization
// List from an IdToken and an IdTagInfo that are already validated.
func ExampleNewAuthorizationData() {
	ciString, err := types.NewCiString20Type("RFID-ABC123")
	if err != nil {
		fmt.Println(err)

		return
	}

	info, err := types.NewIdTagInfo(types.IdTagInfoFields{
		ExpiryDate:  nil,
		ParentIdTag: nil,
		Status:      types.AuthorizationStatusAccepted,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	entry, err := types.NewAuthorizationData(types.AuthorizationDataFields{
		IdTag:     types.NewIdToken(ciString),
		IdTagInfo: &info,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(entry)
	// Output:
	// AuthorizationData{idTag: RFID-ABC123, idTagInfo: IdTagInfo{status: Accepted}}
}

// ExampleNewAuthorizationData_deleteEntry shows an entry without idTagInfo.
// In a Differential update it deletes the idTag from the Local
// Authorization List (section 7.1).
func ExampleNewAuthorizationData_deleteEntry() {
	ciString, err := types.NewCiString20Type("RFID-OLD")
	if err != nil {
		fmt.Println(err)

		return
	}

	entry, err := types.NewAuthorizationData(types.AuthorizationDataFields{
		IdTag:     types.NewIdToken(ciString),
		IdTagInfo: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(entry, entry.IdTagInfo() == nil)
	// Output:
	// AuthorizationData{idTag: RFID-OLD} true
}
