//go:build !functional && !integration

package ocpp16types

import "testing"

func TestNewIdTagInfo_AllStatuses(t *testing.T) {
	t.Parallel()

	for _, status := range []AuthorizationStatus{
		AuthorizationStatusAccepted,
		AuthorizationStatusBlocked,
		AuthorizationStatusExpired,
		AuthorizationStatusInvalid,
		AuthorizationStatusConcurrentTx,
	} {
		info := mustIdTagInfo(t, status)

		if info.Status() != status {
			t.Errorf(ErrorMethodMismatch, "Status()", info.Status(), status)
		}

		if info.ExpiryDate() != nil || info.ParentIdTag() != nil {
			t.Errorf("NewIdTagInfo() = %v, want no optional fields", info)
		}
	}
}

func TestNewIdTagInfo_AllFields(t *testing.T) {
	t.Parallel()

	expiry := mustDateTime(t, "2024-12-31T23:59:59Z")
	parent := mustIdToken(t, "PARENT")
	fields := IdTagInfoFields{
		ExpiryDate:  &expiry,
		ParentIdTag: &parent,
		Status:      AuthorizationStatusAccepted,
	}

	info, err := NewIdTagInfo(fields)
	if err != nil {
		t.Fatalf("NewIdTagInfo() error = %v", err)
	}

	// The IdTagInfo keeps its own copies of the caller's values.
	*fields.ParentIdTag = mustIdToken(t, "OTHER")

	wantString(
		t,
		"ExpiryDate()",
		info.ExpiryDate().String(),
		"2024-12-31T23:59:59Z",
	)
	wantString(t, "ParentIdTag()", info.ParentIdTag().String(), "PARENT")
	wantString(
		t,
		"String()",
		info.String(),
		"IdTagInfo{expiryDate: 2024-12-31T23:59:59Z, parentIdTag: PARENT, "+
			"status: Accepted}",
	)
}

func TestNewIdTagInfo_InvalidStatus(t *testing.T) {
	t.Parallel()

	_, err := NewIdTagInfo(IdTagInfoFields{
		ExpiryDate:  nil,
		ParentIdTag: nil,
		Status:      testUnknownValue,
	})

	requireValidationError(t, err, ValidationError{
		Field:   fieldStatus,
		Type:    typeAuthorizationStatus,
		Value:   testUnknownValue,
		Rule:    "not a value of the AuthorizationStatus enumeration",
		Section: sectionAuthorizationStatus,
		Err:     ErrInvalidValue,
	})
}

func TestNewIdTagInfo_EmptyStatus(t *testing.T) {
	t.Parallel()

	_, err := NewIdTagInfo(IdTagInfoFields{
		ExpiryDate:  nil,
		ParentIdTag: nil,
		Status:      "",
	})

	requireValidationError(t, err, ValidationError{
		Field:   fieldStatus,
		Type:    typeAuthorizationStatus,
		Value:   "",
		Rule:    idTagInfoStatusRule,
		Section: sectionIdTagInfo,
		Err:     ErrEmptyValue,
	})
}
