package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = UpdateType("")

// UpdateType is the OCPP 1.6 enumeration UpdateType: "Type of update for a
// SendLocalList.req."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.48 UpdateType.
type UpdateType string

// [UpdateType] values, as defined in OCPP 1.6 Edition 2, section 7.48.
const (
	// UpdateTypeDifferential is "Differential": "Indicates that the
	// current Local Authorization List must be updated with the values
	// in this message."
	UpdateTypeDifferential UpdateType = "Differential"
	// UpdateTypeFull is "Full": "Indicates that the current Local
	// Authorization List must be replaced by the values in this
	// message."
	UpdateTypeFull UpdateType = "Full"
)

// IsValid reports whether the value is one of the [UpdateType] values in OCPP
// 1.6 Edition 2, section 7.48.
func (u UpdateType) IsValid() bool {
	switch u {
	case UpdateTypeDifferential, UpdateTypeFull:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (u UpdateType) String() string {
	return string(u)
}

// ParseUpdateType returns the [UpdateType] whose value is exactly input, as
// spelled in OCPP 1.6 Edition 2, section 7.48. The match is case-sensitive and
// input is not trimmed. For example, ParseUpdateType("Full") returns
// UpdateTypeFull, but ParseUpdateType("full") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     UpdateType values of section 7.48.
func ParseUpdateType(input string) (UpdateType, error) {
	return parseEnum[UpdateType](input, "UpdateType", "7.48")
}
