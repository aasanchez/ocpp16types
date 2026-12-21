//go:build !functional && !integration

package ocpp16types

import (
	"errors"
	"testing"
)

func TestNewAuthorizationData_WithIdTagInfo(t *testing.T) {
	t.Parallel()

	info := mustIdTagInfo(t, AuthorizationStatusBlocked)

	data, err := NewAuthorizationData(AuthorizationDataFields{
		IdTag:     mustIdToken(t, testIdTag),
		IdTagInfo: &info,
	})
	if err != nil {
		t.Fatalf("NewAuthorizationData() error = %v", err)
	}

	wantString(t, "IdTag()", data.IdTag().String(), testIdTag)
	wantString(
		t,
		"IdTagInfo().Status()",
		data.IdTagInfo().Status().String(),
		"Blocked",
	)
	wantString(
		t,
		"String()",
		data.String(),
		"AuthorizationData{idTag: RFID-1, idTagInfo: IdTagInfo{status: "+
			"Blocked}}",
	)
}

func TestNewAuthorizationData_WithoutIdTagInfo(t *testing.T) {
	t.Parallel()

	// For a Differential update, an absent idTagInfo deletes the entry
	// (section 7.1).
	data, err := NewAuthorizationData(AuthorizationDataFields{
		IdTag:     mustIdToken(t, testIdTag),
		IdTagInfo: nil,
	})
	if err != nil {
		t.Fatalf("NewAuthorizationData() error = %v", err)
	}

	if data.IdTagInfo() != nil {
		t.Errorf("IdTagInfo() = %v, want nil", data.IdTagInfo())
	}

	wantString(t, "String()", data.String(), "AuthorizationData{idTag: RFID-1}")
}

func TestNewAuthorizationData_ZeroIdTagInfo(t *testing.T) {
	t.Parallel()

	_, err := NewAuthorizationData(AuthorizationDataFields{
		IdTag:     IdToken{},
		IdTagInfo: &IdTagInfo{},
	})

	requireValidationError(t, err, ValidationError{
		Field:   "idTagInfo.status",
		Type:    typeAuthorizationStatus,
		Value:   "",
		Rule:    idTagInfoStatusRule,
		Section: sectionIdTagInfo,
		Err:     ErrEmptyValue,
	})
}

func TestNewAuthorizationData_InvalidIdTagInfoStatus(t *testing.T) {
	t.Parallel()

	_, err := NewAuthorizationData(AuthorizationDataFields{
		IdTag: IdToken{},
		IdTagInfo: &IdTagInfo{
			expiryDate:  nil,
			parentIdTag: nil,
			status:      AuthorizationStatus(testUnknownValue),
		},
	})

	found := ValidationErrors(err)
	if len(found) != oneItem {
		t.Fatalf("ValidationErrors(%v) has %d errors, want 1", err, len(found))
	}

	if found[firstIndex].Field != "idTagInfo.status" ||
		!errors.Is(err, ErrInvalidValue) {
		t.Errorf(
			"error = %v, want idTagInfo.status wrapping ErrInvalidValue",
			err,
		)
	}
}
