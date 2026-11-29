package ocpp16types

import (
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*AuthorizationData)(nil)

// AuthorizationDataFields holds the validated fields of an
// AuthorizationData (section 7.1). Build IdTag with NewIdToken and
// IdTagInfo with NewIdTagInfo; NewAuthorizationData checks them.
type AuthorizationDataFields struct {
	// IdTag is idTag, IdToken, 1..1. Spec: "Required. The identifier to
	// which this authorization applies."
	IdTag IdToken
	// IdTagInfo is idTagInfo, IdTagInfo, 0..1. Spec: "Optional. (Required
	// when UpdateType is Full) This contains information about
	// authorization status, expiry and parent id." Set it to nil to leave
	// the field absent.
	IdTagInfo *IdTagInfo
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

// IdTag returns idTag (section 7.1): "The identifier to which this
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

// NewAuthorizationData creates a new AuthorizationData from validated
// fields.
//
// It returns a *ValidationError for the field "idTagInfo.status" that wraps
// ErrInvalidValue if IdTagInfo is set but its status is not an
// AuthorizationStatus value, as in the zero value IdTagInfo{}. Status is
// required (section 7.27). An IdTagInfo from NewIdTagInfo always passes.
func NewAuthorizationData(
	fields AuthorizationDataFields,
) (AuthorizationData, error) {
	if fields.IdTagInfo != nil {
		err := fields.IdTagInfo.validate()
		if err != nil {
			return AuthorizationData{}, inField("idTagInfo", err)
		}
	}

	return AuthorizationData{
		idTag:     fields.IdTag,
		idTagInfo: copyPointer(fields.IdTagInfo),
	}, nil
}
