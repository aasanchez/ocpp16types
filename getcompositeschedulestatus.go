package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = GetCompositeScheduleStatus("")

// GetCompositeScheduleStatus is the OCPP 1.6 enumeration
// GetCompositeScheduleStatus: "Status returned in response to
// GetCompositeSchedule.req."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.26 GetCompositeScheduleStatus.
type GetCompositeScheduleStatus string

// [GetCompositeScheduleStatus] values, as defined in OCPP 1.6 Edition 2,
// section 7.26.
const (
	// GetCompositeScheduleStatusAccepted is "Accepted": "Request has
	// been accepted and will be executed."
	GetCompositeScheduleStatusAccepted GetCompositeScheduleStatus = "Accepted"
	// GetCompositeScheduleStatusRejected is "Rejected": "Request has not
	// been accepted and will not be executed."
	GetCompositeScheduleStatusRejected GetCompositeScheduleStatus = "Rejected"
)

// IsValid reports whether the value is one of the [GetCompositeScheduleStatus]
// values in OCPP 1.6 Edition 2, section 7.26.
func (g GetCompositeScheduleStatus) IsValid() bool {
	switch g {
	case GetCompositeScheduleStatusAccepted,
		GetCompositeScheduleStatusRejected:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (g GetCompositeScheduleStatus) String() string {
	return string(g)
}

// ParseGetCompositeScheduleStatus returns the [GetCompositeScheduleStatus]
// whose value is exactly input, as spelled in OCPP 1.6 Edition 2, section 7.26.
// The match is case-sensitive and input is not trimmed. For example,
// ParseGetCompositeScheduleStatus("Accepted") returns
// GetCompositeScheduleStatusAccepted, but
// ParseGetCompositeScheduleStatus("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     GetCompositeScheduleStatus values of section 7.26.
func ParseGetCompositeScheduleStatus(
	input string,
) (GetCompositeScheduleStatus, error) {
	return parseEnum[GetCompositeScheduleStatus](
		input,
		"GetCompositeScheduleStatus",
		"7.26",
	)
}
