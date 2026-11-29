package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = TriggerMessageStatus("")

// TriggerMessageStatus represents the result of a TriggerMessage request.
type TriggerMessageStatus string

// TriggerMessageStatus enumeration values as defined in OCPP 1.6.
const (
	TriggerMessageStatusAccepted       TriggerMessageStatus = "Accepted"
	TriggerMessageStatusRejected       TriggerMessageStatus = "Rejected"
	TriggerMessageStatusNotImplemented TriggerMessageStatus = "NotImplemented"
)

// IsValid checks if the TriggerMessageStatus value is valid per OCPP 1.6.
func (t TriggerMessageStatus) IsValid() bool {
	switch t {
	case TriggerMessageStatusAccepted,
		TriggerMessageStatusRejected,
		TriggerMessageStatusNotImplemented:
		return true
	default:
		return false
	}
}

// String returns the string representation of TriggerMessageStatus.
func (t TriggerMessageStatus) String() string {
	return string(t)
}

// ParseTriggerMessageStatus returns the TriggerMessageStatus whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.44. The match is case-sensitive and
// input is not trimmed. For example, ParseTriggerMessageStatus("Accepted") returns
// TriggerMessageStatusAccepted, but ParseTriggerMessageStatus("accepted") returns an error.
//
// ParseTriggerMessageStatus returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the TriggerMessageStatus values. This includes an empty input.
func ParseTriggerMessageStatus(input string) (TriggerMessageStatus, error) {
	return parseEnum[TriggerMessageStatus](input, "TriggerMessageStatus", "7.44")
}
