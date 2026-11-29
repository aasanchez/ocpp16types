package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = GetCompositeScheduleStatus("")

// GetCompositeScheduleStatus represents the result of a GetCompositeSchedule
// request as defined in OCPP 1.6.
type GetCompositeScheduleStatus string

// GetCompositeScheduleStatus enumeration values as defined in OCPP 1.6.
const (
	GetCompositeScheduleStatusAccepted GetCompositeScheduleStatus = "Accepted"
	GetCompositeScheduleStatusRejected GetCompositeScheduleStatus = "Rejected"
)

// IsValid checks if the GetCompositeScheduleStatus value is valid per OCPP 1.6.
func (g GetCompositeScheduleStatus) IsValid() bool {
	switch g {
	case GetCompositeScheduleStatusAccepted,
		GetCompositeScheduleStatusRejected:
		return true
	default:
		return false
	}
}

// String returns the string representation of GetCompositeScheduleStatus.
func (g GetCompositeScheduleStatus) String() string {
	return string(g)
}

// ParseGetCompositeScheduleStatus returns the GetCompositeScheduleStatus whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.26. The match is case-sensitive and
// input is not trimmed. For example, ParseGetCompositeScheduleStatus("Accepted") returns
// GetCompositeScheduleStatusAccepted, but ParseGetCompositeScheduleStatus("accepted") returns an error.
//
// ParseGetCompositeScheduleStatus returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the GetCompositeScheduleStatus values. This includes an empty input.
func ParseGetCompositeScheduleStatus(input string) (GetCompositeScheduleStatus, error) {
	return parseEnum[GetCompositeScheduleStatus](input, "GetCompositeScheduleStatus", "7.26")
}
