package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = UpdateType("")

// UpdateType represents the type of update to apply to the local
// authorization list.
type UpdateType string

// UpdateType enumeration values as defined in OCPP 1.6.
const (
	// UpdateTypeFull replaces the whole local authorization list.
	UpdateTypeFull UpdateType = "Full"
	// UpdateTypeDifferential applies changes to the local authorization list.
	UpdateTypeDifferential UpdateType = "Differential"
)

// IsValid checks if the UpdateType value is valid per OCPP 1.6.
func (u UpdateType) IsValid() bool {
	switch u {
	case UpdateTypeFull, UpdateTypeDifferential:
		return true
	default:
		return false
	}
}

// String returns the string representation of UpdateType.
func (u UpdateType) String() string {
	return string(u)
}

// ParseUpdateType returns the UpdateType whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.48. The match is case-sensitive and
// input is not trimmed. For example, ParseUpdateType("Full") returns
// UpdateTypeFull, but ParseUpdateType("full") returns an error.
//
// ParseUpdateType returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the UpdateType values. This includes an empty input.
func ParseUpdateType(input string) (UpdateType, error) {
	return parseEnum[UpdateType](input, "UpdateType", "7.48")
}
