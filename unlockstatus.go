package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = UnlockStatus("")

// UnlockStatus represents the result of an UnlockConnector request.
type UnlockStatus string

// UnlockStatus enumeration values as defined in OCPP 1.6.
const (
	// UnlockStatusUnlocked indicates the connector has unlocked successfully.
	UnlockStatusUnlocked UnlockStatus = "Unlocked"
	// UnlockStatusUnlockFailed indicates the connector failed to unlock.
	UnlockStatusUnlockFailed UnlockStatus = "UnlockFailed"
	// UnlockStatusNotSupported indicates the Charge Point has no connector
	// lock.
	UnlockStatusNotSupported UnlockStatus = "NotSupported"
)

// IsValid checks if the UnlockStatus value is valid per OCPP 1.6.
func (u UnlockStatus) IsValid() bool {
	switch u {
	case UnlockStatusUnlocked,
		UnlockStatusUnlockFailed,
		UnlockStatusNotSupported:
		return true
	default:
		return false
	}
}

// String returns the string representation of UnlockStatus.
func (u UnlockStatus) String() string {
	return string(u)
}

// ParseUnlockStatus returns the UnlockStatus whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.46. The match is case-sensitive and
// input is not trimmed. For example, ParseUnlockStatus("Unlocked") returns
// UnlockStatusUnlocked, but ParseUnlockStatus("unlocked") returns an error.
//
// ParseUnlockStatus returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the UnlockStatus values. This includes an empty input.
func ParseUnlockStatus(input string) (UnlockStatus, error) {
	return parseEnum[UnlockStatus](input, "UnlockStatus", "7.46")
}
