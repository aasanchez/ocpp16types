package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ChargingProfileStatus("")

// ChargingProfileStatus is the OCPP 1.6 enumeration ChargingProfileStatus:
// "Status returned in response to SetChargingProfile.req."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.11 ChargingProfileStatus.
type ChargingProfileStatus string

// [ChargingProfileStatus] values, as defined in OCPP 1.6 Edition 2, section
// 7.11.
const (
	// ChargingProfileStatusAccepted is "Accepted": "Request has been
	// accepted and will be executed."
	ChargingProfileStatusAccepted ChargingProfileStatus = "Accepted"
	// ChargingProfileStatusRejected is "Rejected": "Request has not been
	// accepted and will not be executed."
	ChargingProfileStatusRejected ChargingProfileStatus = "Rejected"
	// ChargingProfileStatusNotSupported is "NotSupported": "Charge Point
	// indicates that the request is not supported."
	ChargingProfileStatusNotSupported ChargingProfileStatus = "NotSupported"
)

// IsValid reports whether the value is one of the [ChargingProfileStatus]
// values in OCPP 1.6 Edition 2, section 7.11.
func (c ChargingProfileStatus) IsValid() bool {
	switch c {
	case ChargingProfileStatusAccepted,
		ChargingProfileStatusRejected,
		ChargingProfileStatusNotSupported:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ChargingProfileStatus) String() string {
	return string(c)
}

// ParseChargingProfileStatus returns the [ChargingProfileStatus] whose value is
// exactly input, as spelled in OCPP 1.6 Edition 2, section 7.11. The match is
// case-sensitive and input is not trimmed. For example,
// ParseChargingProfileStatus("Accepted") returns ChargingProfileStatusAccepted,
// but ParseChargingProfileStatus("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ChargingProfileStatus values of section 7.11.
func ParseChargingProfileStatus(input string) (ChargingProfileStatus, error) {
	return parseEnum[ChargingProfileStatus](
		input,
		"ChargingProfileStatus",
		"7.11",
	)
}
