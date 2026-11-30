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

// [MessageTrigger] values, as defined in OCPP 1.6 Edition 2, section 7.32.
const (
	// MessageTriggerBootNotification is "BootNotification": "To trigger
	// a BootNotification request"
	MessageTriggerBootNotification MessageTrigger = "BootNotification"
	// MessageTriggerDiagnosticsStatusNotification is
	// "DiagnosticsStatusNotification": "To trigger a
	// DiagnosticsStatusNotification request"
	MessageTriggerDiagnosticsStatusNotification MessageTrigger = "DiagnosticsStatusNotification"
	// MessageTriggerFirmwareStatusNotification is
	// "FirmwareStatusNotification": "To trigger a
	// FirmwareStatusNotification request"
	MessageTriggerFirmwareStatusNotification MessageTrigger = "FirmwareStatusNotification"
	// MessageTriggerHeartbeat is "Heartbeat": "To trigger a Heartbeat
	// request"
	MessageTriggerHeartbeat MessageTrigger = "Heartbeat"
	// MessageTriggerMeterValues is "MeterValues": "To trigger a
	// MeterValues request"
	MessageTriggerMeterValues MessageTrigger = "MeterValues"
	// MessageTriggerStatusNotification is "StatusNotification": "To
	// trigger a StatusNotification request"
	MessageTriggerStatusNotification MessageTrigger = "StatusNotification"
)

// IsValid reports whether the value is one of the [MessageTrigger] values in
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

// ParseMessageTrigger returns the [MessageTrigger] whose value is exactly
// input, as spelled in OCPP 1.6 Edition 2, section 7.32. The match is
// case-sensitive and input is not trimmed. For example,
// ParseMessageTrigger("BootNotification") returns
// MessageTriggerBootNotification, but ParseMessageTrigger("bootnotification")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     MessageTrigger values of section 7.32.
func ParseMessageTrigger(input string) (MessageTrigger, error) {
	return parseEnum[MessageTrigger](input, "MessageTrigger", "7.32")
}
