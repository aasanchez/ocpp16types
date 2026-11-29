package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = RemoteStartStopStatus("")

// RemoteStartStopStatus is the result of a RemoteStartTransaction.req or
// RemoteStopTransaction.req request. Both RemoteStartTransaction.conf and
// RemoteStopTransaction.conf use it for their status field.
//
// Spec: OCPP 1.6 Edition 2, section 7.39 RemoteStartStopStatus.
type RemoteStartStopStatus string

// RemoteStartStopStatus enumeration values as defined in OCPP 1.6 Edition 2,
// section 7.39.
const (
	// RemoteStartStopStatusAccepted means the command will be executed.
	RemoteStartStopStatusAccepted RemoteStartStopStatus = "Accepted"
	// RemoteStartStopStatusRejected means the command will not be executed.
	RemoteStartStopStatusRejected RemoteStartStopStatus = "Rejected"
)

// IsValid reports whether the value is one of the RemoteStartStopStatus
// values in OCPP 1.6 Edition 2, section 7.39.
func (r RemoteStartStopStatus) IsValid() bool {
	switch r {
	case RemoteStartStopStatusAccepted,
		RemoteStartStopStatusRejected:
		return true
	default:
		return false
	}
}

// String returns the string representation of RemoteStartStopStatus.
func (r RemoteStartStopStatus) String() string {
	return string(r)
}

// ParseRemoteStartStopStatus returns the RemoteStartStopStatus whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.39. The match is case-sensitive and
// input is not trimmed. For example, ParseRemoteStartStopStatus("Accepted") returns
// RemoteStartStopStatusAccepted, but ParseRemoteStartStopStatus("accepted") returns an error.
//
// ParseRemoteStartStopStatus returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the RemoteStartStopStatus values. This includes an empty input.
func ParseRemoteStartStopStatus(input string) (RemoteStartStopStatus, error) {
	return parseEnum[RemoteStartStopStatus](input, "RemoteStartStopStatus", "7.39")
}
