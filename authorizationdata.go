package ocpp16types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*AuthorizationData)(nil)

// AuthorizationDataInput holds the raw fields of an AuthorizationData
// (section 7.1). NewAuthorizationData validates them.
type AuthorizationDataInput struct {
	// IdTag is idTag, IdToken, 1..1. Spec: "Required. The identifier to
	// which this authorization applies."
	IdTag string
	// IdTagInfo is idTagInfo, IdTagInfo, 0..1. Spec: "Optional. (Required
	// when UpdateType is Full) This contains information about
	// authorization status, expiry and parent id." Set it to nil to leave
	// the field absent.
	IdTagInfo *IdTagInfoInput
}

// IdTagInfoInput holds the raw fields of an IdTagInfo (section 7.27).
type IdTagInfoInput struct {
	// Status is status, AuthorizationStatus, 1..1 (section 7.2).
	Status string
	// ExpiryDate is expiryDate, dateTime, 0..1, as an RFC 3339 string
	// (section 3.15).
	ExpiryDate *string
	// ParentIdTag is parentIdTag, IdToken, 0..1 (section 7.28).
	ParentIdTag *string
}

// AuthorizationData is the OCPP 1.6 class AuthorizationData: "Elements that
// constitute an entry of a Local Authorization List update."
//
// Fields: idTag (IdToken, 1..1) and idTagInfo (IdTagInfo, 0..1).
//
// For a Differential update the spec says: "If this element is present, then
// this entry SHALL be added or updated in the Local Authorization List. If
// this element is absent, than the entry for this idtag in the Local
// Authorization List SHALL be deleted." The rule "Required when UpdateType is
// Full" depends on the SendLocalList.req message, so this type does not
// check it.
//
// Spec: OCPP 1.6 Edition 2, section 7.1 AuthorizationData.
type AuthorizationData struct {
	idTag     IdToken
	idTagInfo *IdTagInfo
}

// IdTag returns idTag (OCPP 1.6, 7.1): "The identifier to which this
// authorization applies."
func (a AuthorizationData) IdTag() IdToken {
	return a.idTag
}

// IdTagInfo returns a copy of idTagInfo (section 7.1), or nil if the field
// is absent. Spec: "This contains information about authorization status,
// expiry and parent id."
func (a AuthorizationData) IdTagInfo() *IdTagInfo {
	if a.idTagInfo == nil {
		return nil
	}

	copiedIdTagInfo := *a.idTagInfo

	return &copiedIdTagInfo
}

// String implements the fmt.Stringer interface, returning a human-readable
// representation of the AuthorizationData for debugging purposes.
func (a AuthorizationData) String() string {
	result := "AuthorizationData{IdTag: " + a.idTag.String()

	if a.idTagInfo != nil {
		result += ", IdTagInfo: " + a.idTagInfo.String()
	}

	result += "}"

	return result
}

// NewAuthorizationData creates a new AuthorizationData from the given input.
//
// It checks every field and returns an error that joins one
// *ValidationError for each rule that fails (see ValidationErrors). Each
// one wraps ErrInvalidValue unless stated otherwise. The rules:
//   - IdTag is an IdToken: a CiString20Type of at most 20 printable ASCII
//     characters (sections 7.28, 7.15 and 2.2). An empty IdTag is valid.
//   - When IdTagInfo is set: Status is an AuthorizationStatus value
//     (section 7.2), ExpiryDate is a valid dateTime (section 3.15) and
//     ParentIdTag is a valid IdToken (section 7.28).
func NewAuthorizationData(
	input AuthorizationDataInput,
) (AuthorizationData, error) {
	var errs []error

	ciString, err := NewCiString20Type(input.IdTag)
	if err != nil {
		errs = append(errs, inField("idTag", err))
	}

	var idTagInfo *IdTagInfo

	if input.IdTagInfo != nil {
		info, err := buildIdTagInfo(*input.IdTagInfo)
		if err != nil {
			errs = append(errs, inField("idTagInfo", err))
		} else {
			idTagInfo = &info
		}
	}

	if len(errs) > errCountZero {
		return AuthorizationData{}, errors.Join(errs...)
	}

	return AuthorizationData{
		idTag:     NewIdToken(ciString),
		idTagInfo: idTagInfo,
	}, nil
}

// buildIdTagInfo builds an IdTagInfo (section 7.27) from input. It checks
// every field and joins the errors.
func buildIdTagInfo(input IdTagInfoInput) (IdTagInfo, error) {
	var errs []error

	idTagInfo, err := NewIdTagInfo(AuthorizationStatus(input.Status))
	if err != nil {
		errs = append(errs, err)
	}

	if input.ExpiryDate != nil {
		expiryDate, err := NewDateTime(*input.ExpiryDate)
		if err != nil {
			errs = append(errs, inField("expiryDate", err))
		} else {
			idTagInfo = idTagInfo.WithExpiryDate(expiryDate)
		}
	}

	if input.ParentIdTag != nil {
		ciString, err := NewCiString20Type(*input.ParentIdTag)
		if err != nil {
			errs = append(errs, inField("parentIdTag", err))
		} else {
			idTagInfo = idTagInfo.WithParentIdTag(NewIdToken(ciString))
		}
	}

	if len(errs) > errCountZero {
		return IdTagInfo{}, errors.Join(errs...)
	}

	return idTagInfo, nil
}
