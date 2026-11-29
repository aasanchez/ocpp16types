package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ReservationStatus("")

// ReservationStatus is the OCPP 1.6 enumeration ReservationStatus: "Status in
// ReserveNow.conf."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.40 ReservationStatus.
type ReservationStatus string

// [ReservationStatus] values, as defined in OCPP 1.6 Edition 2, section 7.40.
const (
	// ReservationStatusAccepted is "Accepted": "Reservation has been
	// made."
	ReservationStatusAccepted ReservationStatus = "Accepted"
	// ReservationStatusFaulted is "Faulted": "Reservation has not been
	// made, because connectors or specified connector are in a faulted
	// state."
	ReservationStatusFaulted ReservationStatus = "Faulted"
	// ReservationStatusOccupied is "Occupied": "Reservation has not been
	// made. All connectors or the specified connector are occupied."
	ReservationStatusOccupied ReservationStatus = "Occupied"
	// ReservationStatusRejected is "Rejected": "Reservation has not been
	// made. Charge Point is not configured to accept reservations."
	ReservationStatusRejected ReservationStatus = "Rejected"
	// ReservationStatusUnavailable is "Unavailable": "Reservation has
	// not been made, because connectors or specified connector are in an
	// unavailable state."
	ReservationStatusUnavailable ReservationStatus = "Unavailable"
)

// IsValid reports whether the value is one of the [ReservationStatus] values in
// OCPP 1.6 Edition 2, section 7.40.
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

// String returns the value as written in the spec.
func (r ReservationStatus) String() string {
	return string(r)
}

// ParseReservationStatus returns the [ReservationStatus] whose value is exactly
// input, as spelled in OCPP 1.6 Edition 2, section 7.40. The match is
// case-sensitive and input is not trimmed. For example,
// ParseReservationStatus("Accepted") returns ReservationStatusAccepted, but
// ParseReservationStatus("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ReservationStatus values of section 7.40.
func ParseReservationStatus(input string) (ReservationStatus, error) {
	return parseEnum[ReservationStatus](input, "ReservationStatus", "7.40")
}
