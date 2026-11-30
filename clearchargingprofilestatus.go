package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ClearChargingProfileStatus("")

// ClearChargingProfileStatus is the OCPP 1.6 enumeration
// ClearChargingProfileStatus: "Status returned in response to
// ClearChargingProfile.req."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.21 ClearChargingProfileStatus.
type ClearChargingProfileStatus string

// [ClearChargingProfileStatus] values, as defined in OCPP 1.6 Edition 2,
// section 7.21.
const (
	// ClearChargingProfileStatusAccepted is "Accepted": "Request has
	// been accepted and will be executed."
	ClearChargingProfileStatusAccepted ClearChargingProfileStatus = "Accepted"
	// ClearChargingProfileStatusUnknown is "Unknown": "No Charging
	// Profile(s) were found matching the request."
	ClearChargingProfileStatusUnknown ClearChargingProfileStatus = "Unknown"
)

// IsValid reports whether the value is one of the [ClearChargingProfileStatus]
// values in OCPP 1.6 Edition 2, section 7.21.
func (c ClearChargingProfileStatus) IsValid() bool {
	switch c {
	case ClearChargingProfileStatusAccepted,
		ClearChargingProfileStatusUnknown:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ClearChargingProfileStatus) String() string {
	return string(c)
}

// ParseClearChargingProfileStatus returns the [ClearChargingProfileStatus]
// whose value is exactly input, as spelled in OCPP 1.6 Edition 2, section 7.21.
// The match is case-sensitive and input is not trimmed. For example,
// ParseClearChargingProfileStatus("Accepted") returns
// ClearChargingProfileStatusAccepted, but
// ParseClearChargingProfileStatus("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ClearChargingProfileStatus values of section 7.21.
func ParseClearChargingProfileStatus(
	input string,
) (ClearChargingProfileStatus, error) {
	return parseEnum[ClearChargingProfileStatus](
		input,
		"ClearChargingProfileStatus",
		"7.21",
	)
}
