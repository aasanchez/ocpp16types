//go:build !functional && !integration

package ocpp16types_test

import (
	"testing"

	st "github.com/evcorehq/ocpp16types"
)

func FuzzIdTagInfo(f *testing.F) {
	f.Add("Accepted", false, "", false, "")
	f.Add("Blocked", false, "", false, "")
	f.Add("Expired", false, "", false, "")
	f.Add("Invalid", false, "", false, "")
	f.Add("ConcurrentTx", false, "", false, "")
	f.Add("", false, "", false, "")
	f.Add("bogus", false, "", false, "")
	f.Add(
		"Accepted",
		true, "2024-01-15T10:30:00Z",
		true, "PARENT01",
	)

	f.Fuzz(func(
		t *testing.T,
		statusText string,
		hasExpiry bool, expiry string,
		hasParent bool, parent string,
	) {
		skipLarge(t, statusText)
		skipLarge(t, expiry)
		skipLarge(t, parent)

		info, err := st.NewIdTagInfo(st.IdTagInfoFields{
			ExpiryDate:  nil,
			ParentIdTag: nil,
			Status:      st.AuthorizationStatus(statusText),
		})
		if err != nil {
			checkRejected(t, info, err, isExpectedError)

			return
		}

		checkStatus(t, info, statusText)

		if hasExpiry {
			info = checkExpiryDate(t, info, expiry)
		}

		if hasParent {
			checkParentIdTag(t, info, parent)
		}
	})
}

// checkStatus checks that an IdTagInfo that NewIdTagInfo accepted has a
// valid status.
func checkStatus(t *testing.T, info st.IdTagInfo, statusText string) {
	t.Helper()

	if !info.Status().IsValid() {
		t.Fatalf("Status().IsValid() = false for %q", statusText)
	}
}

// checkExpiryDate sets the expiryDate of info when expiry is a valid
// dateTime, checks that it is set, and returns the new IdTagInfo.
func checkExpiryDate(
	t *testing.T,
	info st.IdTagInfo,
	expiry string,
) st.IdTagInfo {
	t.Helper()

	dateTime, err := st.NewDateTime(expiry)
	if err != nil {
		return info
	}

	info, err = st.NewIdTagInfo(st.IdTagInfoFields{
		ExpiryDate:  &dateTime,
		ParentIdTag: info.ParentIdTag(),
		Status:      info.Status(),
	})
	if err != nil || info.ExpiryDate() == nil {
		t.Fatal("ExpiryDate nil after set")
	}

	return info
}

// checkParentIdTag sets the parentIdTag of info when parent is a valid
// CiString20Type, and checks that it is set.
func checkParentIdTag(t *testing.T, info st.IdTagInfo, parent string) {
	t.Helper()

	ciString, err := st.NewCiString20Type(parent)
	if err != nil {
		return
	}

	token := st.NewIdToken(ciString)

	info, err = st.NewIdTagInfo(st.IdTagInfoFields{
		ExpiryDate:  info.ExpiryDate(),
		ParentIdTag: &token,
		Status:      info.Status(),
	})
	if err != nil || info.ParentIdTag() == nil {
		t.Fatal("ParentIdTag nil after set")
	}
}
