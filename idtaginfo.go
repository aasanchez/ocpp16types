package ocpp16types

import (
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*IdTagInfo)(nil)

// idTagInfoStatusRule is the Rule of the [*ValidationError] for an [IdTagInfo]
// without status (section 7.27).
const idTagInfoStatusRule = "Required. This contains whether the idTag " +
	"has been accepted or not by the Central System."

// IdTagInfoFields holds the validated fields of an [IdTagInfo]
// (section 7.27). Build each field with its own constructor ([NewDateTime],
// [NewIdToken], [ParseAuthorizationStatus]); [NewIdTagInfo] checks them.
type IdTagInfoFields struct {
	// ExpiryDate is expiryDate, dateTime, 0..1. Spec: "Optional. This
	// contains the date at which idTag should be removed from the
	// Authorization Cache." Set it to nil to leave the field absent.
	ExpiryDate *DateTime
	// ParentIdTag is parentIdTag, [IdToken], 0..1. Spec: "Optional. This
	// contains the parent-identifier." Set it to nil to leave the field
	// absent.
	ParentIdTag *IdToken
	// Status is status, [AuthorizationStatus], 1..1 (section 7.2). Spec:
	// "Required. This contains whether the idTag has been accepted or not
	// by the Central System."
	Status AuthorizationStatus
}

// IdTagInfo is the OCPP 1.6 IdTagInfo class (section 7.27): "Contains status
// information about an identifier. It is returned in Authorize, Start
// Transaction and Stop Transaction responses. If expiryDate is not given, the
// status has no end date."
//
// Fields: expiryDate (dateTime, 0..1), parentIdTag ([IdToken], 0..1) and
// status ([AuthorizationStatus], 1..1).
//
// The Go name follows the spec spelling (IdTagInfo, not IDTagInfo). See
// CONTRIBUTING.md, "Naming".
//
// Do not compare two IdTagInfo values with ==. IdTagInfo keeps each optional
// field as a pointer to a private copy, so == compares the pointers: two
// values with the same fields are not == when an optional field is set.
// Compare the accessors one by one instead; for an optional field, check for
// nil first, then compare the values.
//
// Spec: OCPP 1.6 Edition 2, section 7.27 IdTagInfo.
type IdTagInfo struct {
	expiryDate  *DateTime // Optional
	parentIdTag *IdToken  // Optional
	status      AuthorizationStatus
}

// NewIdTagInfo creates a new [IdTagInfo] from validated fields.
//
// It returns a [*ValidationError] for the field "status" if:
//   - Status is empty. The spec marks status as "Required" (section 7.27).
//     The error wraps [ErrEmptyValue].
//   - Status is not one of the [AuthorizationStatus] values (section 7.2).
//     The error wraps [ErrInvalidValue].
func NewIdTagInfo(fields IdTagInfoFields) (IdTagInfo, error) {
	info := copyIdTagInfo(fields)

	err := info.validate()
	if err != nil {
		return IdTagInfo{}, err
	}

	return info, nil
}

// copyIdTagInfo copies checked fields into an [IdTagInfo].
func copyIdTagInfo(fields IdTagInfoFields) IdTagInfo {
	return IdTagInfo{
		expiryDate:  copyPointer(fields.ExpiryDate),
		parentIdTag: copyPointer(fields.ParentIdTag),
		status:      fields.Status,
	}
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

// ParentIdTag returns a copy of parentIdTag (section 7.27), or nil if the
// field is absent. Spec: "This contains the parent-identifier."
func (i IdTagInfo) ParentIdTag() *IdToken {
	if i.parentIdTag == nil {
		return nil
	}

	copiedParentIdTag := *i.parentIdTag

	return &copiedParentIdTag
}

// Status returns status (section 7.27). Spec: "Required. This contains
// whether the idTag has been accepted or not by the Central System."
func (i IdTagInfo) Status() AuthorizationStatus {
	return i.status
}

// String returns a text form of the [IdTagInfo] for debugging. It lists
// each field that is set, in spec order, under its spec field name.
// For example:
//
//	IdTagInfo{expiryDate: 2025-01-02T15:04:05Z, status: Accepted}
//
// The format may change between releases; do not parse it.
func (i IdTagInfo) String() string {
	result := "IdTagInfo{"

	if i.expiryDate != nil {
		result += "expiryDate: " + i.expiryDate.String() + ", "
	}

	if i.parentIdTag != nil {
		result += "parentIdTag: " + i.parentIdTag.String() + ", "
	}

	result += "status: " + i.status.String() + "}"

	return result
}

// validate reports whether the [IdTagInfo] meets the rules of section 7.27.
// It returns nil for every value from [NewIdTagInfo].
//
// The zero value IdTagInfo{} does not pass: it has no status, and the spec
// marks status as "Required" (section 7.27). For the zero value, validate
// returns a [*ValidationError] for status that wraps [ErrEmptyValue]. A
// constructor that takes an IdTagInfo calls validate to reject the zero
// value. validate never panics.
func (i IdTagInfo) validate() error {
	return requiredEnum(
		"status",
		"AuthorizationStatus",
		i.status,
		idTagInfoStatusRule,
		"7.27",
		"7.2",
	)
}
