package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = UpdateStatus("")

// UpdateStatus represents the result of a SendLocalList request.
type UpdateStatus string

// UpdateStatus enumeration values as defined in OCPP 1.6.
const (
	// UpdateStatusAccepted indicates the local authorization list update was
	// accepted.
	UpdateStatusAccepted UpdateStatus = "Accepted"
	// UpdateStatusFailed indicates the local authorization list update failed.
	UpdateStatusFailed UpdateStatus = "Failed"
	// UpdateStatusNotSupported indicates the Charge Point does not support
	// local authorization lists.
	UpdateStatusNotSupported UpdateStatus = "NotSupported"
	// UpdateStatusVersionMismatch indicates a version number mismatch.
	UpdateStatusVersionMismatch UpdateStatus = "VersionMismatch"
)

// IsValid checks if the UpdateStatus value is valid per OCPP 1.6.
func (u UpdateStatus) IsValid() bool {
	switch u {
	case UpdateStatusAccepted,
		UpdateStatusFailed,
		UpdateStatusNotSupported,
		UpdateStatusVersionMismatch:
		return true
	default:
		return false
	}
}

// String returns the string representation of UpdateStatus.
func (u UpdateStatus) String() string {
	return string(u)
}

// ParseUpdateStatus returns the UpdateStatus whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.47. The match is case-sensitive and
// input is not trimmed. For example, ParseUpdateStatus("Accepted") returns
// UpdateStatusAccepted, but ParseUpdateStatus("accepted") returns an error.
//
// ParseUpdateStatus returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the UpdateStatus values. This includes an empty input.
func ParseUpdateStatus(input string) (UpdateStatus, error) {
	return parseEnum[UpdateStatus](input, "UpdateStatus", "7.47")
}
