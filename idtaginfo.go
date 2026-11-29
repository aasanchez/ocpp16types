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
// Fields: status (AuthorizationStatus, required), expiryDate (dateTime,
// optional) and parentIdTag (IdToken, optional).
//
// The Go name follows the spec spelling (IdTagInfo, not IDTagInfo). See
// CONTRIBUTING.md, "Naming".
type IdTagInfo struct {
	status      AuthorizationStatus
	expiryDate  *DateTime // Optional
	parentIdTag *IdToken  // Optional
}

// NewIdTagInfo creates a new IdTagInfo with the given status.
// ExpiryDate and ParentIdTag are optional and can be set separately.
// Returns a *ValidationError that wraps ErrInvalidValue if status is not an
// AuthorizationStatus value (section 7.2).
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

// Status returns the authorization status.
func (i IdTagInfo) Status() AuthorizationStatus {
	return i.status
}

// ExpiryDate returns a defensive copy of the expiry date, or nil if not set.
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

// WithExpiryDate sets the expiry date and returns the IdTagInfo.
func (i IdTagInfo) WithExpiryDate(expiryDate DateTime) IdTagInfo {
	i.expiryDate = &expiryDate

	return i
}

// WithParentIdTag sets parentIdTag (OCPP 1.6, 7.27) and returns the IdTagInfo.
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
