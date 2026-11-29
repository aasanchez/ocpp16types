package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = MessageTrigger("")

// MessageTrigger is the OCPP 1.6 enumeration MessageTrigger: "Type of request
// to be triggered in a TriggerMessage.req."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.32 MessageTrigger.
type MessageTrigger string

// Alias for shorter constant names within this package.
type mt = MessageTrigger

// MessageTrigger values, as defined in OCPP 1.6 Edition 2, section 7.32.
const (
	// MessageTriggerBootNotification is "BootNotification": "To trigger
	// a BootNotification request"
	MessageTriggerBootNotification mt = "BootNotification"
	// MessageTriggerDiagnosticsStatusNotification is
	// "DiagnosticsStatusNotification": "To trigger a
	// DiagnosticsStatusNotification request"
	MessageTriggerDiagnosticsStatusNotification mt = "DiagnosticsStatusNotification"
	// MessageTriggerFirmwareStatusNotification is
	// "FirmwareStatusNotification": "To trigger a
	// FirmwareStatusNotification request"
	MessageTriggerFirmwareStatusNotification mt = "FirmwareStatusNotification"
	// MessageTriggerHeartbeat is "Heartbeat": "To trigger a Heartbeat
	// request"
	MessageTriggerHeartbeat mt = "Heartbeat"
	// MessageTriggerMeterValues is "MeterValues": "To trigger a
	// MeterValues request"
	MessageTriggerMeterValues mt = "MeterValues"
	// MessageTriggerStatusNotification is "StatusNotification": "To
	// trigger a StatusNotification request"
	MessageTriggerStatusNotification mt = "StatusNotification"
)

// IsValid reports whether the value is one of the MessageTrigger values in
// OCPP 1.6 Edition 2, section 7.32.
func (m MessageTrigger) IsValid() bool {
	switch m {
	case MessageTriggerBootNotification,
		MessageTriggerDiagnosticsStatusNotification,
		MessageTriggerFirmwareStatusNotification,
		MessageTriggerHeartbeat,
		MessageTriggerMeterValues,
		MessageTriggerStatusNotification:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (m MessageTrigger) String() string {
	return string(m)
}

// ParseMessageTrigger returns the MessageTrigger whose value is exactly input,
// as spelled in OCPP 1.6 Edition 2, section 7.32. The match is case-sensitive
// and input is not trimmed. For example,
// ParseMessageTrigger("BootNotification") returns
// MessageTriggerBootNotification, but ParseMessageTrigger("bootnotification")
// returns an error.
//
// ParseMessageTrigger returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the MessageTrigger values. This includes an empty input.
func ParseMessageTrigger(input string) (MessageTrigger, error) {
	return parseEnum[MessageTrigger](input, "MessageTrigger", "7.32")
}
