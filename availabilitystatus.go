package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = AvailabilityStatus("")

// AvailabilityStatus represents the result of a ChangeAvailability request
// as defined in OCPP 1.6.
type AvailabilityStatus string

// AvailabilityStatus enumeration values as defined in OCPP 1.6.
const (
	AvailabilityStatusAccepted  AvailabilityStatus = "Accepted"
	AvailabilityStatusRejected  AvailabilityStatus = "Rejected"
	AvailabilityStatusScheduled AvailabilityStatus = "Scheduled"
)

// IsValid checks if the AvailabilityStatus value is valid per OCPP 1.6.
func (a AvailabilityStatus) IsValid() bool {
	switch a {
	case AvailabilityStatusAccepted,
		AvailabilityStatusRejected,
		AvailabilityStatusScheduled:
		return true
	default:
		return false
	}
}

// String returns the string representation of AvailabilityStatus.
func (a AvailabilityStatus) String() string {
	return string(a)
}

// ParseAvailabilityStatus returns the AvailabilityStatus whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.3. The match is case-sensitive and
// input is not trimmed. For example, ParseAvailabilityStatus("Accepted") returns
// AvailabilityStatusAccepted, but ParseAvailabilityStatus("accepted") returns an error.
//
// ParseAvailabilityStatus returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the AvailabilityStatus values. This includes an empty input.
func ParseAvailabilityStatus(input string) (AvailabilityStatus, error) {
	return parseEnum[AvailabilityStatus](input, "AvailabilityStatus", "7.3")
}
