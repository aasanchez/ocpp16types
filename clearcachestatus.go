package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ClearCacheStatus("")

// ClearCacheStatus is the OCPP 1.6 enumeration ClearCacheStatus: "Status
// returned in response to ClearCache.req."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.20 ClearCacheStatus.
type ClearCacheStatus string

// [ClearCacheStatus] values, as defined in OCPP 1.6 Edition 2, section 7.20.
const (
	// ClearCacheStatusAccepted is "Accepted": "Command has been
	// executed."
	ClearCacheStatusAccepted ClearCacheStatus = "Accepted"
	// ClearCacheStatusRejected is "Rejected": "Command has not been
	// executed."
	ClearCacheStatusRejected ClearCacheStatus = "Rejected"
)

// IsValid reports whether the value is one of the [ClearCacheStatus] values in
// OCPP 1.6 Edition 2, section 7.20.
func (c ClearCacheStatus) IsValid() bool {
	switch c {
	case ClearCacheStatusAccepted,
		ClearCacheStatusRejected:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ClearCacheStatus) String() string {
	return string(c)
}

// ParseClearCacheStatus returns the [ClearCacheStatus] whose value is exactly
// input, as spelled in OCPP 1.6 Edition 2, section 7.20. The match is
// case-sensitive and input is not trimmed. For example,
// ParseClearCacheStatus("Accepted") returns ClearCacheStatusAccepted, but
// ParseClearCacheStatus("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ClearCacheStatus values of section 7.20.
func ParseClearCacheStatus(input string) (ClearCacheStatus, error) {
	return parseEnum[ClearCacheStatus](input, "ClearCacheStatus", "7.20")
}
