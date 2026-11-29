package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ResetStatus("")

// ResetStatus represents the result of a Reset request.
type ResetStatus string

// ResetStatus enumeration values as defined in OCPP 1.6.
const (
	ResetStatusAccepted ResetStatus = "Accepted"
	ResetStatusRejected ResetStatus = "Rejected"
)

// IsValid checks if the ResetStatus value is valid per OCPP 1.6.
func (r ResetStatus) IsValid() bool {
	switch r {
	case ResetStatusAccepted,
		ResetStatusRejected:
		return true
	default:
		return false
	}
}

// String returns the string representation of ResetStatus.
func (r ResetStatus) String() string {
	return string(r)
}

// ParseResetStatus returns the ResetStatus whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.41. The match is case-sensitive and
// input is not trimmed. For example, ParseResetStatus("Accepted") returns
// ResetStatusAccepted, but ParseResetStatus("accepted") returns an error.
//
// ParseResetStatus returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the ResetStatus values. This includes an empty input.
func ParseResetStatus(input string) (ResetStatus, error) {
	return parseEnum[ResetStatus](input, "ResetStatus", "7.41")
}
