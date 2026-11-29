package ocpp16types

import (
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*IdTagInfo)(nil)

// IdTagInfo is the OCPP 1.6 IdTagInfo class (section 7.27): "Contains status
// information about an identifier. It is returned in Authorize, Start
// Transaction and Stop Transaction responses. If expiryDate is not given, the
// status has no end date."
//
// Fields: expiryDate (dateTime, 0..1), parentIdTag (IdToken, 0..1) and
// status (AuthorizationStatus, 1..1).
//
// The Go name follows the spec spelling (IdTagInfo, not IDTagInfo). See
// CONTRIBUTING.md, "Naming".
//
// Spec: OCPP 1.6 Edition 2, section 7.27 IdTagInfo.
type IdTagInfo struct {
	status      AuthorizationStatus
	expiryDate  *DateTime // Optional
	parentIdTag *IdToken  // Optional
}

// NewIdTagInfo creates a new IdTagInfo with the given status. Use
// WithExpiryDate and WithParentIdTag to set the optional fields.
//
// It returns a *ValidationError that wraps ErrInvalidValue if status is not
// one of the AuthorizationStatus values (section 7.2). The spec marks status
// as "Required" (section 7.27).
func NewIdTagInfo(status AuthorizationStatus) (IdTagInfo, error) {
	if !status.IsValid() {
		return IdTagInfo{}, invalidEnum(
			"status",
			"AuthorizationStatus",
			string(status),
			"7.2",
		)
	}

	return IdTagInfo{
		status:      status,
		expiryDate:  nil,
		parentIdTag: nil,
	}, nil
}

// Status returns status (section 7.27). Spec: "Required. This contains
// whether the idTag has been accepted or not by the Central System."
func (i IdTagInfo) Status() AuthorizationStatus {
	return i.status
}

// ExpiryDate returns a copy of expiryDate (section 7.27), or nil if the
// field is absent. Spec: "Optional. This contains the date at which idTag
// should be removed from the Authorization Cache." If it is absent, "the
// status has no end date".
func (i IdTagInfo) ExpiryDate() *DateTime {
	if i.expiryDate == nil {
		return nil
	}

	copiedExpiryDate := *i.expiryDate

	return &copiedExpiryDate
}

// ParentIdTag returns a defensive copy of parentIdTag (OCPP 1.6, 7.27), or nil
// if not set. The spec says: "This contains the parent-identifier."
func (i IdTagInfo) ParentIdTag() *IdToken {
	if i.parentIdTag == nil {
		return nil
	}

	copiedParentIdTag := *i.parentIdTag

	return &copiedParentIdTag
}

// WithExpiryDate returns a copy of the IdTagInfo with expiryDate
// (section 7.27) set.
func (i IdTagInfo) WithExpiryDate(expiryDate DateTime) IdTagInfo {
	i.expiryDate = &expiryDate

	return i
}

// WithParentIdTag returns a copy of the IdTagInfo with parentIdTag
// (section 7.27) set.
func (i IdTagInfo) WithParentIdTag(parentIdTag IdToken) IdTagInfo {
	i.parentIdTag = &parentIdTag

	return i
}

// String implements the fmt.Stringer interface, returning a human-readable
// representation of the IdTagInfo for debugging purposes.
func (i IdTagInfo) String() string {
	result := "IdTagInfo{Status: " + i.status.String()

	if i.expiryDate != nil {
		result += ", ExpiryDate: " + i.expiryDate.String()
	}

	if i.parentIdTag != nil {
		result += ", ParentIdTag: " + i.parentIdTag.String()
	}

	result += "}"

	return result
}
