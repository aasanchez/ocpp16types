package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = UpdateStatus("")

// UpdateStatus is the OCPP 1.6 enumeration UpdateStatus: "Type of update for
// a SendLocalList.req."
//
// UpdateStatus is the status field of SendLocalList.conf. The spec text above
// is quoted as written in section 7.47.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.47 UpdateStatus.
type UpdateStatus string

// [UpdateStatus] values, as defined in OCPP 1.6 Edition 2, section 7.47.
const (
	// UpdateStatusAccepted is "Accepted": "Local Authorization List
	// successfully updated."
	UpdateStatusAccepted UpdateStatus = "Accepted"
	// UpdateStatusFailed is "Failed": "Failed to update the Local
	// Authorization List."
	UpdateStatusFailed UpdateStatus = "Failed"
	// UpdateStatusNotSupported is "NotSupported": "Update of Local
	// Authorization List is not supported by Charge Point."
	UpdateStatusNotSupported UpdateStatus = "NotSupported"
	// UpdateStatusVersionMismatch is "VersionMismatch": "Version number
	// in the request for a differential update is less or equal then
	// version number of current list."
	UpdateStatusVersionMismatch UpdateStatus = "VersionMismatch"
)

// IsValid reports whether the value is one of the [UpdateStatus] values in OCPP
// 1.6 Edition 2, section 7.47.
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

// String returns the value as written in the spec.
func (u UpdateStatus) String() string {
	return string(u)
}

// ParseUpdateStatus returns the [UpdateStatus] whose value is exactly input, as
// spelled in OCPP 1.6 Edition 2, section 7.47. The match is case-sensitive and
// input is not trimmed. For example, ParseUpdateStatus("Accepted") returns
// UpdateStatusAccepted, but ParseUpdateStatus("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     UpdateStatus values of section 7.47.
func ParseUpdateStatus(input string) (UpdateStatus, error) {
	return parseEnum[UpdateStatus](input, "UpdateStatus", "7.47")
}
