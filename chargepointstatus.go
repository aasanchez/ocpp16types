package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ChargePointStatus("")

// ChargePointStatus is the OCPP 1.6 enumeration ChargePointStatus: "Status
// reported in StatusNotification.req. A status can be reported for the Charge
// Point main controller (connectorId = 0) or for a specific connector. Status
// for the Charge Point main controller is a subset of the enumeration:
// Available, Unavailable or Faulted."
//
// States considered Operative are: Available, Preparing, Charging,
// SuspendedEVSE, SuspendedEV, Finishing, Reserved. States considered
// Inoperative are: Unavailable, Faulted.
//
// This type does not check the connectorId rule: that rule belongs to the
// StatusNotification.req message.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.7 ChargePointStatus, with errata
// v4.0 item 3.55.
type ChargePointStatus string

// [ChargePointStatus] values, as defined in OCPP 1.6 Edition 2, section 7.7.
const (
	// ChargePointStatusAvailable is "Available": "When a Connector
	// becomes available for a new user (Operative)"
	ChargePointStatusAvailable ChargePointStatus = "Available"
	// ChargePointStatusPreparing is "Preparing": "When a Connector
	// becomes no longer available for a new user but there is no ongoing
	// Transaction (yet). Typically a Connector is in preparing state
	// when a user presents a tag, inserts a cable or a vehicle occupies
	// the parking bay (Operative)"
	ChargePointStatusPreparing ChargePointStatus = "Preparing"
	// ChargePointStatusCharging is "Charging": "When the contactor of a
	// Connector closes, allowing the vehicle to charge (Operative)"
	ChargePointStatusCharging ChargePointStatus = "Charging"
	// ChargePointStatusSuspendedEVSE is "SuspendedEVSE": "When the EV is
	// connected to the EVSE but the EVSE is not offering energy to the
	// EV, e.g. due to a smart charging restriction, local supply power
	// constraints, or as the result of StartTransaction.conf indicating
	// that charging is not allowed etc. (Operative)"
	ChargePointStatusSuspendedEVSE ChargePointStatus = "SuspendedEVSE"
	// ChargePointStatusSuspendedEV is "SuspendedEV": "When the EV is
	// connected to the EVSE and the EVSE is willing and ready to offer
	// energy, but EV is not asking or taking energy. For example: A
	// Charge Point using mode 3: if the EV is in B2 this also means
	// SuspendedEV. (Operative)"
	//
	// This is the text of errata v4.0 item 3.55, which replaces the
	// Edition 2 text.
	ChargePointStatusSuspendedEV ChargePointStatus = "SuspendedEV"
	// ChargePointStatusFinishing is "Finishing": "When a Transaction has
	// stopped at a Connector, but the Connector is not yet available for
	// a new user, e.g. the cable has not been removed or the vehicle has
	// not left the parking bay (Operative)"
	ChargePointStatusFinishing ChargePointStatus = "Finishing"
	// ChargePointStatusReserved is "Reserved": "When a Connector becomes
	// reserved as a result of a Reserve Now command (Operative)"
	ChargePointStatusReserved ChargePointStatus = "Reserved"
	// ChargePointStatusUnavailable is "Unavailable": "When a Connector
	// becomes unavailable as the result of a Change Availability command
	// or an event upon which the Charge Point transitions to unavailable
	// at its discretion. Upon receipt of a Change Availability command,
	// the status MAY change immediately or the change MAY be scheduled.
	// When scheduled, the Status Notification shall be send when the
	// availability change becomes effective (Inoperative)"
	ChargePointStatusUnavailable ChargePointStatus = "Unavailable"
	// ChargePointStatusFaulted is "Faulted": "When a Charge Point or
	// connector has reported an error and is not available for energy
	// delivery . (Inoperative)."
	ChargePointStatusFaulted ChargePointStatus = "Faulted"
)

// IsValid reports whether the value is one of the [ChargePointStatus] values in
// OCPP 1.6 Edition 2, section 7.7.
func (c ChargePointStatus) IsValid() bool {
	switch c {
	case ChargePointStatusAvailable,
		ChargePointStatusPreparing,
		ChargePointStatusCharging,
		ChargePointStatusSuspendedEVSE,
		ChargePointStatusSuspendedEV,
		ChargePointStatusFinishing,
		ChargePointStatusReserved,
		ChargePointStatusUnavailable,
		ChargePointStatusFaulted:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ChargePointStatus) String() string {
	return string(c)
}

// ParseChargePointStatus returns the [ChargePointStatus] whose value is exactly
// input, as spelled in OCPP 1.6 Edition 2, section 7.7. The match is
// case-sensitive and input is not trimmed. For example,
// ParseChargePointStatus("Available") returns ChargePointStatusAvailable, but
// ParseChargePointStatus("available") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ChargePointStatus values of section 7.7.
func ParseChargePointStatus(input string) (ChargePointStatus, error) {
	return parseEnum[ChargePointStatus](input, "ChargePointStatus", "7.7")
}
