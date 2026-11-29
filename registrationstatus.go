package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = RegistrationStatus("")

// RegistrationStatus is the OCPP 1.6 enumeration RegistrationStatus: "Result
// of registration in response to BootNotification.req."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.38 RegistrationStatus.
type RegistrationStatus string

// [RegistrationStatus] values, as defined in OCPP 1.6 Edition 2, section 7.38.
const (
	// RegistrationStatusAccepted is "Accepted": "Charge point is
	// accepted by Central System."
	RegistrationStatusAccepted RegistrationStatus = "Accepted"
	// RegistrationStatusPending is "Pending": "Central System is not yet
	// ready to accept the Charge Point. Central System may send messages
	// to retrieve information or prepare the Charge Point."
	RegistrationStatusPending RegistrationStatus = "Pending"
	// RegistrationStatusRejected is "Rejected": "Charge point is not
	// accepted by Central System. This may happen when the Charge Point
	// id is not known by Central System."
	RegistrationStatusRejected RegistrationStatus = "Rejected"
)

// IsValid reports whether the value is one of the [RegistrationStatus] values
// in OCPP 1.6 Edition 2, section 7.38.
func (r RegistrationStatus) IsValid() bool {
	switch r {
	case RegistrationStatusAccepted,
		RegistrationStatusPending,
		RegistrationStatusRejected:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (r RegistrationStatus) String() string {
	return string(r)
}

// ParseRegistrationStatus returns the [RegistrationStatus] whose value is
// exactly input, as spelled in OCPP 1.6 Edition 2, section 7.38. The match is
// case-sensitive and input is not trimmed. For example,
// ParseRegistrationStatus("Accepted") returns RegistrationStatusAccepted, but
// ParseRegistrationStatus("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     RegistrationStatus values of section 7.38.
func ParseRegistrationStatus(input string) (RegistrationStatus, error) {
	return parseEnum[RegistrationStatus](input, "RegistrationStatus", "7.38")
}
