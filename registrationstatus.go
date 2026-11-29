package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = RegistrationStatus("")

// RegistrationStatus represents the result of a BootNotification request.
type RegistrationStatus string

// RegistrationStatus enumeration values as defined in OCPP 1.6.
const (
	RegistrationStatusAccepted RegistrationStatus = "Accepted"
	RegistrationStatusPending  RegistrationStatus = "Pending"
	RegistrationStatusRejected RegistrationStatus = "Rejected"
)

// IsValid checks if the RegistrationStatus value is valid per OCPP 1.6.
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

// String returns the string representation of RegistrationStatus.
func (r RegistrationStatus) String() string {
	return string(r)
}

// ParseRegistrationStatus returns the RegistrationStatus whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.38. The match is case-sensitive and
// input is not trimmed. For example, ParseRegistrationStatus("Accepted") returns
// RegistrationStatusAccepted, but ParseRegistrationStatus("accepted") returns an error.
//
// ParseRegistrationStatus returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the RegistrationStatus values. This includes an empty input.
func ParseRegistrationStatus(input string) (RegistrationStatus, error) {
	return parseEnum[RegistrationStatus](input, "RegistrationStatus", "7.38")
}
