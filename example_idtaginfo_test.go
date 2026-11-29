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

// ExampleIdTagInfo_ExpiryDate shows how to read an optional field. The
// accessor returns nil when the field is absent, so check for nil before
// you read the value.
func ExampleIdTagInfo_ExpiryDate() {
	expiry, err := st.NewDateTime("2026-12-31T23:59:59Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	withExpiry, err := st.NewIdTagInfo(st.IdTagInfoFields{
		Status:     st.AuthorizationStatusAccepted,
		ExpiryDate: &expiry,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	withoutExpiry, err := st.NewIdTagInfo(st.IdTagInfoFields{
		Status: st.AuthorizationStatusAccepted,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, info := range []st.IdTagInfo{withExpiry, withoutExpiry} {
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
