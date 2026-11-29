package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = CancelReservationStatus("")

// CancelReservationStatus represents the result of a CancelReservation request.
type CancelReservationStatus string

// CancelReservationStatus enumeration values as defined in OCPP 1.6.
const (
	CancelReservationStatusAccepted CancelReservationStatus = "Accepted"
	CancelReservationStatusRejected CancelReservationStatus = "Rejected"
)

// IsValid checks if the CancelReservationStatus value is valid per OCPP 1.6.
func (c CancelReservationStatus) IsValid() bool {
	switch c {
	case CancelReservationStatusAccepted,
		CancelReservationStatusRejected:
		return true
	default:
		return false
	}
}

// String returns the string representation of CancelReservationStatus.
func (c CancelReservationStatus) String() string {
	return string(c)
}

// ParseCancelReservationStatus returns the CancelReservationStatus whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.5. The match is case-sensitive and
// input is not trimmed. For example, ParseCancelReservationStatus("Accepted") returns
// CancelReservationStatusAccepted, but ParseCancelReservationStatus("accepted") returns an error.
//
// ParseCancelReservationStatus returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the CancelReservationStatus values. This includes an empty input.
func ParseCancelReservationStatus(input string) (CancelReservationStatus, error) {
	return parseEnum[CancelReservationStatus](input, "CancelReservationStatus", "7.5")
}
