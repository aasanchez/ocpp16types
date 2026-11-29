package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = AvailabilityStatus("")

// AvailabilityStatus is the OCPP 1.6 enumeration AvailabilityStatus: "Status
// returned in response to ChangeAvailability.req."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.3 AvailabilityStatus.
type AvailabilityStatus string

// [AvailabilityStatus] values, as defined in OCPP 1.6 Edition 2, section 7.3.
const (
	// AvailabilityStatusAccepted is "Accepted": "Request has been
	// accepted and will be executed."
	AvailabilityStatusAccepted AvailabilityStatus = "Accepted"
	// AvailabilityStatusRejected is "Rejected": "Request has not been
	// accepted and will not be executed."
	AvailabilityStatusRejected AvailabilityStatus = "Rejected"
	// AvailabilityStatusScheduled is "Scheduled": "Request has been
	// accepted and will be executed when transaction(s) in progress have
	// finished."
	AvailabilityStatusScheduled AvailabilityStatus = "Scheduled"
)

// IsValid reports whether the value is one of the [AvailabilityStatus] values
// in OCPP 1.6 Edition 2, section 7.3.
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

// String returns the value as written in the spec.
func (a AvailabilityStatus) String() string {
	return string(a)
}

// ParseAvailabilityStatus returns the [AvailabilityStatus] whose value is
// exactly input, as spelled in OCPP 1.6 Edition 2, section 7.3. The match is
// case-sensitive and input is not trimmed. For example,
// ParseAvailabilityStatus("Accepted") returns AvailabilityStatusAccepted, but
// ParseAvailabilityStatus("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     AvailabilityStatus values of section 7.3.
func ParseAvailabilityStatus(input string) (AvailabilityStatus, error) {
	return parseEnum[AvailabilityStatus](input, "AvailabilityStatus", "7.3")
}
