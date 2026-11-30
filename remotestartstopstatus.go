package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = RemoteStartStopStatus("")

// RemoteStartStopStatus is the OCPP 1.6 enumeration RemoteStartStopStatus:
// "The result of a RemoteStartTransaction.req or RemoteStopTransaction.req
// request."
//
// Both RemoteStartTransaction.conf and RemoteStopTransaction.conf use it for
// their status field.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.39 RemoteStartStopStatus.
type RemoteStartStopStatus string

// [RemoteStartStopStatus] values, as defined in OCPP 1.6 Edition 2, section
// 7.39.
const (
	// RemoteStartStopStatusAccepted is "Accepted": "Command will be
	// executed."
	RemoteStartStopStatusAccepted RemoteStartStopStatus = "Accepted"
	// RemoteStartStopStatusRejected is "Rejected": "Command will not be
	// executed."
	RemoteStartStopStatusRejected RemoteStartStopStatus = "Rejected"
)

// IsValid reports whether the value is one of the [RemoteStartStopStatus]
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

// String returns the value as written in the spec.
func (r RemoteStartStopStatus) String() string {
	return string(r)
}

// ParseRemoteStartStopStatus returns the [RemoteStartStopStatus] whose value is
// exactly input, as spelled in OCPP 1.6 Edition 2, section 7.39. The match is
// case-sensitive and input is not trimmed. For example,
// ParseRemoteStartStopStatus("Accepted") returns RemoteStartStopStatusAccepted,
// but ParseRemoteStartStopStatus("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     RemoteStartStopStatus values of section 7.39.
func ParseRemoteStartStopStatus(input string) (RemoteStartStopStatus, error) {
	return parseEnum[RemoteStartStopStatus](
		input,
		"RemoteStartStopStatus",
		"7.39",
	)
}
