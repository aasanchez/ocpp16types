package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ReservationStatus("")

// ReservationStatus represents the result of a ReserveNow request.
type ReservationStatus string

// ReservationStatus enumeration values as defined in OCPP 1.6.
const (
	ReservationStatusAccepted    ReservationStatus = "Accepted"
	ReservationStatusFaulted     ReservationStatus = "Faulted"
	ReservationStatusOccupied    ReservationStatus = "Occupied"
	ReservationStatusRejected    ReservationStatus = "Rejected"
	ReservationStatusUnavailable ReservationStatus = "Unavailable"
)

// IsValid checks if the ReservationStatus value is valid per OCPP 1.6.
func (r ReservationStatus) IsValid() bool {
	switch r {
	case ReservationStatusAccepted,
		ReservationStatusFaulted,
		ReservationStatusOccupied,
		ReservationStatusRejected,
		ReservationStatusUnavailable:
		return true
	default:
		return false
	}
}

// String returns the string representation of ReservationStatus.
func (r ReservationStatus) String() string {
	return string(r)
}

// ParseReservationStatus returns the ReservationStatus whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.40. The match is case-sensitive and
// input is not trimmed. For example, ParseReservationStatus("Accepted") returns
// ReservationStatusAccepted, but ParseReservationStatus("accepted") returns an error.
//
// ParseReservationStatus returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the ReservationStatus values. This includes an empty input.
func ParseReservationStatus(input string) (ReservationStatus, error) {
	return parseEnum[ReservationStatus](input, "ReservationStatus", "7.40")
}
