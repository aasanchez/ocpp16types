package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ResetStatus("")

// ResetStatus is the OCPP 1.6 enumeration ResetStatus: "Result of Reset.req."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.41 ResetStatus.
type ResetStatus string

// [ResetStatus] values, as defined in OCPP 1.6 Edition 2, section 7.41.
const (
	// ResetStatusAccepted is "Accepted": "Command will be executed."
	ResetStatusAccepted ResetStatus = "Accepted"
	// ResetStatusRejected is "Rejected": "Command will not be executed."
	ResetStatusRejected ResetStatus = "Rejected"
)

// IsValid reports whether the value is one of the [ResetStatus] values in OCPP
// 1.6 Edition 2, section 7.41.
func (r ResetStatus) IsValid() bool {
	switch r {
	case ResetStatusAccepted,
		ResetStatusRejected:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (r ResetStatus) String() string {
	return string(r)
}

// ParseResetStatus returns the [ResetStatus] whose value is exactly input, as
// spelled in OCPP 1.6 Edition 2, section 7.41. The match is case-sensitive and
// input is not trimmed. For example, ParseResetStatus("Accepted") returns
// ResetStatusAccepted, but ParseResetStatus("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ResetStatus values of section 7.41.
func ParseResetStatus(input string) (ResetStatus, error) {
	return parseEnum[ResetStatus](input, "ResetStatus", "7.41")
}
