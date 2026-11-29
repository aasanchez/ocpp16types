package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ChargePointStatus("")

// ChargePointStatus represents the status of a connector or the entire Charge
// Point as defined in OCPP 1.6.
type ChargePointStatus string

// ChargePointStatus enumeration values as defined in OCPP 1.6.
const (
	ChargePointStatusAvailable     ChargePointStatus = "Available"
	ChargePointStatusPreparing     ChargePointStatus = "Preparing"
	ChargePointStatusCharging      ChargePointStatus = "Charging"
	ChargePointStatusSuspendedEV   ChargePointStatus = "SuspendedEV"
	ChargePointStatusSuspendedEVSE ChargePointStatus = "SuspendedEVSE"
	ChargePointStatusFinishing     ChargePointStatus = "Finishing"
	ChargePointStatusReserved      ChargePointStatus = "Reserved"
	ChargePointStatusUnavailable   ChargePointStatus = "Unavailable"
	ChargePointStatusFaulted       ChargePointStatus = "Faulted"
)

// IsValid checks if the ChargePointStatus value is valid per OCPP 1.6.
func (c ChargePointStatus) IsValid() bool {
	switch c {
	case ChargePointStatusAvailable,
		ChargePointStatusPreparing,
		ChargePointStatusCharging,
		ChargePointStatusSuspendedEV,
		ChargePointStatusSuspendedEVSE,
		ChargePointStatusFinishing,
		ChargePointStatusReserved,
		ChargePointStatusUnavailable,
		ChargePointStatusFaulted:
		return true
	default:
		return false
	}
}

// String returns the string representation of ChargePointStatus.
func (c ChargePointStatus) String() string {
	return string(c)
}

// ParseChargePointStatus returns the ChargePointStatus whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.7. The match is case-sensitive and
// input is not trimmed. For example, ParseChargePointStatus("Available") returns
// ChargePointStatusAvailable, but ParseChargePointStatus("available") returns an error.
//
// ParseChargePointStatus returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the ChargePointStatus values. This includes an empty input.
func ParseChargePointStatus(input string) (ChargePointStatus, error) {
	return parseEnum[ChargePointStatus](input, "ChargePointStatus", "7.7")
}
