package ocpp16types_test

import (
	"fmt"

	st "github.com/aasanchez/ocpp16types"
)

// ExampleNewAuthorizationData builds an entry of the Local Authorization
// List from an IdToken and an IdTagInfo that are already validated.
func ExampleNewAuthorizationData() {
	ciString, err := st.NewCiString20Type("RFID-ABC123")
	if err != nil {
		fmt.Println(err)

		return
	}

	info, err := st.NewIdTagInfo(st.IdTagInfoFields{
		Status: st.AuthorizationStatusAccepted,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	entry, err := st.NewAuthorizationData(st.AuthorizationDataFields{
		IdTag:     st.NewIdToken(ciString),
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
	ciString, err := st.NewCiString20Type("RFID-OLD")
	if err != nil {
		fmt.Println(err)

		return
	}

	entry, err := st.NewAuthorizationData(st.AuthorizationDataFields{
		IdTag: st.NewIdToken(ciString),
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(entry, entry.IdTagInfo() == nil)
	// Output:
	// AuthorizationData{idTag: RFID-OLD} true
}
