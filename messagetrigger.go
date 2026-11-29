package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = MessageTrigger("")

// MessageTrigger represents the type of message to trigger from a Charge Point.
type MessageTrigger string

// Alias for shorter constant names within this package.
type mt = MessageTrigger

// MessageTrigger enumeration values as defined in OCPP 1.6.
const (
	// MessageTriggerBootNotification triggers a BootNotification message.
	MessageTriggerBootNotification mt = "BootNotification"
	// MessageTriggerDiagnosticsStatusNotification triggers a
	// DiagnosticsStatusNotification.
	MessageTriggerDiagnosticsStatusNotification mt = ("DiagnosticsStatusNotification")
	// MessageTriggerFirmwareStatusNotification triggers a
	// FirmwareStatusNotification.
	MessageTriggerFirmwareStatusNotification mt = "FirmwareStatusNotification"
	// MessageTriggerHeartbeat triggers a Heartbeat message.
	MessageTriggerHeartbeat mt = "Heartbeat"
	// MessageTriggerMeterValues triggers a MeterValues message.
	MessageTriggerMeterValues mt = "MeterValues"
	// MessageTriggerStatusNotification triggers a StatusNotification message.
	MessageTriggerStatusNotification mt = "StatusNotification"
)

// IsValid checks if the MessageTrigger value is valid per OCPP 1.6.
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

// String returns the string representation of MessageTrigger.
func (m MessageTrigger) String() string {
	return string(m)
}

// ParseMessageTrigger returns the MessageTrigger whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.32. The match is case-sensitive and
// input is not trimmed. For example, ParseMessageTrigger("BootNotification") returns
// MessageTriggerBootNotification, but ParseMessageTrigger("bootnotification") returns an error.
//
// ParseMessageTrigger returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the MessageTrigger values. This includes an empty input.
func ParseMessageTrigger(input string) (MessageTrigger, error) {
	return parseEnum[MessageTrigger](input, "MessageTrigger", "7.32")
}
