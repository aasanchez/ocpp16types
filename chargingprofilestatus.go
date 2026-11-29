package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ChargingProfileStatus("")

// ChargingProfileStatus represents the status returned by the Charge Point
// in response to a SetChargingProfile.req as defined in OCPP 1.6.
type ChargingProfileStatus string

// ChargingProfileStatus enumeration values as defined in OCPP 1.6.
const (
	// ChargingProfileStatusAccepted indicates the request has been accepted
	// and will be executed.
	ChargingProfileStatusAccepted ChargingProfileStatus = "Accepted"
	// ChargingProfileStatusRejected indicates the request has not been
	// accepted and will not be executed.
	ChargingProfileStatusRejected ChargingProfileStatus = "Rejected"
	// ChargingProfileStatusNotSupported indicates that charging profile is
	// not supported by the Charge Point.
	ChargingProfileStatusNotSupported ChargingProfileStatus = "NotSupported"
)

// IsValid checks if the ChargingProfileStatus value is valid per OCPP 1.6.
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

// String returns the string representation of ChargingProfileStatus.
func (c ChargingProfileStatus) String() string {
	return string(c)
}

// ParseChargingProfileStatus returns the ChargingProfileStatus whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.11. The match is case-sensitive and
// input is not trimmed. For example, ParseChargingProfileStatus("Accepted") returns
// ChargingProfileStatusAccepted, but ParseChargingProfileStatus("accepted") returns an error.
//
// ParseChargingProfileStatus returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the ChargingProfileStatus values. This includes an empty input.
func ParseChargingProfileStatus(input string) (ChargingProfileStatus, error) {
	return parseEnum[ChargingProfileStatus](input, "ChargingProfileStatus", "7.11")
}
