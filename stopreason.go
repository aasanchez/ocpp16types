package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = Reason("")

// Reason is the OCPP 1.6 enumeration Reason: "Reason for stopping a
// transaction in StopTransaction.req."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.36 Reason.
type Reason string

// [Reason] values, as defined in OCPP 1.6 Edition 2, section 7.36.
const (
	// ReasonDeAuthorized is "DeAuthorized": "The transaction was stopped
	// because of the authorization status in a StartTransaction.conf"
	ReasonDeAuthorized Reason = "DeAuthorized"
	// ReasonEmergencyStop is "EmergencyStop": "Emergency stop button was
	// used."
	ReasonEmergencyStop Reason = "EmergencyStop"
	// ReasonEVDisconnected is "EVDisconnected": "disconnecting of cable,
	// vehicle moved away from inductive charge unit."
	ReasonEVDisconnected Reason = "EVDisconnected"
	// ReasonHardReset is "HardReset": "A hard reset command was
	// received."
	ReasonHardReset Reason = "HardReset"
	// ReasonLocal is "Local": "Stopped locally on request of the user at
	// the Charge Point. This is a regular termination of a transaction.
	// Examples: presenting an RFID tag, pressing a button to stop."
	ReasonLocal Reason = "Local"
	// ReasonOther is "Other": "Any other reason."
	ReasonOther Reason = "Other"
	// ReasonPowerLoss is "PowerLoss": "Complete loss of power."
	ReasonPowerLoss Reason = "PowerLoss"
	// ReasonReboot is "Reboot": "A locally initiated reset/reboot
	// occurred. (for instance watchdog kicked in)"
	ReasonReboot Reason = "Reboot"
	// ReasonRemote is "Remote": "Stopped remotely on request of the
	// user. This is a regular termination of a transaction. Examples:
	// termination using a smartphone app, exceeding a (non local)
	// prepaid credit."
	ReasonRemote Reason = "Remote"
	// ReasonSoftReset is "SoftReset": "A soft reset command was
	// received."
	ReasonSoftReset Reason = "SoftReset"
	// ReasonUnlockCommand is "UnlockCommand": "Central System sent an
	// Unlock Connector command."
	ReasonUnlockCommand Reason = "UnlockCommand"
)

// IsValid reports whether the value is one of the [Reason] values in OCPP 1.6
// Edition 2, section 7.36.
func (r Reason) IsValid() bool {
	switch r {
	case ReasonDeAuthorized,
		ReasonEmergencyStop,
		ReasonEVDisconnected,
		ReasonHardReset,
		ReasonLocal,
		ReasonOther,
		ReasonPowerLoss,
		ReasonReboot,
		ReasonRemote,
		ReasonSoftReset,
		ReasonUnlockCommand:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (r Reason) String() string {
	return string(r)
}

// ParseReason returns the [Reason] whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.36. The match is case-sensitive and
// input is not trimmed. For example, ParseReason("DeAuthorized") returns
// ReasonDeAuthorized, but ParseReason("deauthorized") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//     -[ErrInvalidValue] if input is any other text that is not one of the Reason
//     values of section 7.36.
func ParseReason(input string) (Reason, error) {
	return parseEnum[Reason](input, "Reason", "7.36")
}
