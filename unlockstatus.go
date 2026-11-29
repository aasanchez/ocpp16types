package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = UnlockStatus("")

// UnlockStatus is the OCPP 1.6 enumeration UnlockStatus: "Status in response
// to UnlockConnector.req."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.46 UnlockStatus.
type UnlockStatus string

// [UnlockStatus] values, as defined in OCPP 1.6 Edition 2, section 7.46.
const (
	// UnlockStatusUnlocked is "Unlocked": "Connector has successfully
	// been unlocked."
	UnlockStatusUnlocked UnlockStatus = "Unlocked"
	// UnlockStatusUnlockFailed is "UnlockFailed": "Failed to unlock the
	// connector: The Charge Point has tried to unlock the connector and
	// has detected that the connector is still locked or the unlock
	// mechanism failed."
	UnlockStatusUnlockFailed UnlockStatus = "UnlockFailed"
	// UnlockStatusNotSupported is "NotSupported": "Charge Point has no
	// connector lock, or ConnectorId is unknown."
	UnlockStatusNotSupported UnlockStatus = "NotSupported"
)

// IsValid reports whether the value is one of the [UnlockStatus] values in OCPP
// 1.6 Edition 2, section 7.46.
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

// String returns the value as written in the spec.
func (u UnlockStatus) String() string {
	return string(u)
}

// ParseUnlockStatus returns the [UnlockStatus] whose value is exactly input, as
// spelled in OCPP 1.6 Edition 2, section 7.46. The match is case-sensitive and
// input is not trimmed. For example, ParseUnlockStatus("Unlocked") returns
// UnlockStatusUnlocked, but ParseUnlockStatus("unlocked") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     UnlockStatus values of section 7.46.
func ParseUnlockStatus(input string) (UnlockStatus, error) {
	return parseEnum[UnlockStatus](input, "UnlockStatus", "7.46")
}
