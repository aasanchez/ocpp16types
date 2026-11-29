package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ClearChargingProfileStatus("")

// ClearChargingProfileStatus represents the result of a ClearChargingProfile
// request as defined in OCPP 1.6.
type ClearChargingProfileStatus string

// ClearChargingProfileStatus enumeration values as defined in OCPP 1.6.
const (
	ClearChargingProfileStatusAccepted ClearChargingProfileStatus = "Accepted"
	ClearChargingProfileStatusUnknown  ClearChargingProfileStatus = "Unknown"
)

// IsValid checks if the ClearChargingProfileStatus value is valid per OCPP 1.6.
func (c ClearChargingProfileStatus) IsValid() bool {
	switch c {
	case ClearChargingProfileStatusAccepted,
		ClearChargingProfileStatusUnknown:
		return true
	default:
		return false
	}
}

// String returns the string representation of ClearChargingProfileStatus.
func (c ClearChargingProfileStatus) String() string {
	return string(c)
}

// ParseClearChargingProfileStatus returns the ClearChargingProfileStatus whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.21. The match is case-sensitive and
// input is not trimmed. For example, ParseClearChargingProfileStatus("Accepted") returns
// ClearChargingProfileStatusAccepted, but ParseClearChargingProfileStatus("accepted") returns an error.
//
// ParseClearChargingProfileStatus returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the ClearChargingProfileStatus values. This includes an empty input.
func ParseClearChargingProfileStatus(input string) (ClearChargingProfileStatus, error) {
	return parseEnum[ClearChargingProfileStatus](input, "ClearChargingProfileStatus", "7.21")
}
