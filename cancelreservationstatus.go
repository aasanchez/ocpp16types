package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = CancelReservationStatus("")

// CancelReservationStatus is the OCPP 1.6 enumeration
// CancelReservationStatus: "Status in CancelReservation.conf."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.5 CancelReservationStatus.
type CancelReservationStatus string

// [CancelReservationStatus] values, as defined in OCPP 1.6 Edition 2, section
// 7.5.
const (
	// CancelReservationStatusAccepted is "Accepted": "Reservation for
	// the identifier has been cancelled."
	CancelReservationStatusAccepted CancelReservationStatus = "Accepted"
	// CancelReservationStatusRejected is "Rejected": "Reservation could
	// not be cancelled, because there is no reservation active for the
	// identifier."
	CancelReservationStatusRejected CancelReservationStatus = "Rejected"
)

// IsValid reports whether the value is one of the [CancelReservationStatus]
// values in OCPP 1.6 Edition 2, section 7.5.
func (c CancelReservationStatus) IsValid() bool {
	switch c {
	case CancelReservationStatusAccepted,
		CancelReservationStatusRejected:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c CancelReservationStatus) String() string {
	return string(c)
}

// ParseCancelReservationStatus returns the [CancelReservationStatus] whose
// value is exactly input, as spelled in OCPP 1.6 Edition 2, section 7.5. The
// match is case-sensitive and input is not trimmed. For example,
// ParseCancelReservationStatus("Accepted") returns
// CancelReservationStatusAccepted, but ParseCancelReservationStatus("accepted")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     CancelReservationStatus values of section 7.5.
func ParseCancelReservationStatus(
	input string,
) (CancelReservationStatus, error) {
	return parseEnum[CancelReservationStatus](
		input,
		"CancelReservationStatus",
		"7.5",
	)
}
