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
