package ocpp16types

import (
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*AuthorizationData)(nil)

// AuthorizationDataFields holds the validated fields of an
// [AuthorizationData] (section 7.1). Build IdTag with [NewIdToken] and
// [IdTagInfo] with [NewIdTagInfo]; [NewAuthorizationData] checks them.
type AuthorizationDataFields struct {
	// IdTag is idTag, [IdToken], 1..1. Spec: "Required. The identifier to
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
// Fields: idTag ([IdToken], 1..1) and idTagInfo ([IdTagInfo], 0..1).
//
// For a Differential update the spec says: "If this element is present, then
// this entry SHALL be added or updated in the Local Authorization List. If
// this element is absent, than the entry for this idtag in the Local
// Authorization List SHALL be deleted." The rule "Required when UpdateType is
// Full" depends on the SendLocalList.req message, so this type does not
// check it.
//
// Do not compare two AuthorizationData values with ==. AuthorizationData keeps
// each optional field as a pointer to a private copy, so == compares the
// pointers: two values with the same fields are not == when an optional field
// is set. Compare the accessors one by one instead; for an optional field,
// check for nil first, then compare the values.
//
// Spec: OCPP 1.6 Edition 2, section 7.1 AuthorizationData.
type AuthorizationData struct {
	idTag     IdToken
	idTagInfo *IdTagInfo
}

// NewAuthorizationData creates a new [AuthorizationData] from validated
// fields.
//
// It returns a [*ValidationError] for the field "idTagInfo.status" if
// [IdTagInfo] is set and:
//   - its status is empty, as in the zero value IdTagInfo{}. The spec marks
//     status as "Required" (section 7.27). The error wraps [ErrEmptyValue].
//   - its status is not one of the [AuthorizationStatus] values
//     (section 7.2). The error wraps [ErrInvalidValue].
//
// An IdTagInfo from [NewIdTagInfo] always passes. A nil IdTagInfo is valid,
// because idTagInfo is optional (0..1, section 7.1).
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

// String returns a text form of the [AuthorizationData] for debugging. It lists
// each field that is set, in spec order, under its spec field name.
// For example:
//
//	AuthorizationData{idTag: RFID-1, idTagInfo: IdTagInfo{status: Accepted}}
//
// The format may change between releases; do not parse it.
func (a AuthorizationData) String() string {
	result := "AuthorizationData{idTag: " + a.idTag.String()

	if a.idTagInfo != nil {
		result += ", idTagInfo: " + a.idTagInfo.String()
	}

	result += "}"

	return result
}
