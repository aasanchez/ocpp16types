package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = TriggerMessageStatus("")

// TriggerMessageStatus is the OCPP 1.6 enumeration TriggerMessageStatus:
// "Status in TriggerMessage.conf."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.44 TriggerMessageStatus.
type TriggerMessageStatus string

// [TriggerMessageStatus] values, as defined in OCPP 1.6 Edition 2, section
// 7.44.
const (
	// TriggerMessageStatusAccepted is "Accepted": "Requested
	// notification will be sent."
	TriggerMessageStatusAccepted TriggerMessageStatus = "Accepted"
	// TriggerMessageStatusRejected is "Rejected": "Requested
	// notification will not be sent."
	TriggerMessageStatusRejected TriggerMessageStatus = "Rejected"
	// TriggerMessageStatusNotImplemented is "NotImplemented": "Requested
	// notification cannot be sent because it is either not implemented
	// or unknown."
	TriggerMessageStatusNotImplemented TriggerMessageStatus = "NotImplemented"
)

// IsValid reports whether the value is one of the [TriggerMessageStatus] values
// in OCPP 1.6 Edition 2, section 7.44.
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

// String returns the value as written in the spec.
func (t TriggerMessageStatus) String() string {
	return string(t)
}

// ParseTriggerMessageStatus returns the [TriggerMessageStatus] whose value is
// exactly input, as spelled in OCPP 1.6 Edition 2, section 7.44. The match is
// case-sensitive and input is not trimmed. For example,
// ParseTriggerMessageStatus("Accepted") returns TriggerMessageStatusAccepted,
// but ParseTriggerMessageStatus("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     TriggerMessageStatus values of section 7.44.
func ParseTriggerMessageStatus(input string) (TriggerMessageStatus, error) {
	return parseEnum[TriggerMessageStatus](
		input,
		"TriggerMessageStatus",
		"7.44",
	)
}
