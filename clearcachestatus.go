package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ClearCacheStatus("")

// ClearCacheStatus represents the result of a ClearCache request.
type ClearCacheStatus string

// ClearCacheStatus enumeration values as defined in OCPP 1.6.
const (
	ClearCacheStatusAccepted ClearCacheStatus = "Accepted"
	ClearCacheStatusRejected ClearCacheStatus = "Rejected"
)

// IsValid checks if the ClearCacheStatus value is valid per OCPP 1.6.
func (c ClearCacheStatus) IsValid() bool {
	switch c {
	case ClearCacheStatusAccepted,
		ClearCacheStatusRejected:
		return true
	default:
		return false
	}
}

// String returns the string representation of ClearCacheStatus.
func (c ClearCacheStatus) String() string {
	return string(c)
}

// ParseClearCacheStatus returns the ClearCacheStatus whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.20. The match is case-sensitive and
// input is not trimmed. For example, ParseClearCacheStatus("Accepted") returns
// ClearCacheStatusAccepted, but ParseClearCacheStatus("accepted") returns an error.
//
// ParseClearCacheStatus returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the ClearCacheStatus values. This includes an empty input.
func ParseClearCacheStatus(input string) (ClearCacheStatus, error) {
	return parseEnum[ClearCacheStatus](input, "ClearCacheStatus", "7.20")
}
