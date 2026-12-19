package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = MessageTriggerEnumType("")

// MessageTriggerEnumType is the enumeration MessageTriggerEnumType of the
// Security Whitepaper: "Type of request to be triggered by trigger messages."
//
// Section 6.16: "MessageTriggerEnumType is used by: ExtendedTriggerMessage.req"
//
// It is not the OCPP 1.6 enumeration [MessageTrigger] (section 7.32), which has
// other values.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 6.16
// MessageTriggerEnumType.
type MessageTriggerEnumType string

// [MessageTriggerEnumType] values, as defined in the Security Whitepaper,
// section 6.16.
const (
	// MessageTriggerEnumTypeBootNotification is "BootNotification": "To trigger
	// BootNotification.req."
	MessageTriggerEnumTypeBootNotification MessageTriggerEnumType = "BootNotification"
	// MessageTriggerEnumTypeLogStatusNotification is "LogStatusNotification":
	// "To trigger LogStatusNotification.req."
	MessageTriggerEnumTypeLogStatusNotification MessageTriggerEnumType = "LogStatusNotification"
	// MessageTriggerEnumTypeFirmwareStatusNotification is
	// "FirmwareStatusNotification": "To trigger
	// SignedFirmwareStatusNotification.req (So the status of the secure
	// firmware update introduced in this document)."
	MessageTriggerEnumTypeFirmwareStatusNotification MessageTriggerEnumType = "FirmwareStatusNotification"
	// MessageTriggerEnumTypeHeartbeat is "Heartbeat": "To trigger
	// Heartbeat.req."
	MessageTriggerEnumTypeHeartbeat MessageTriggerEnumType = "Heartbeat"
	// MessageTriggerEnumTypeMeterValues is "MeterValues": "To trigger
	// MeterValues.req."
	MessageTriggerEnumTypeMeterValues MessageTriggerEnumType = "MeterValues"
	// MessageTriggerEnumTypeSignChargePointCertificate is
	// "SignChargePointCertificate": "To trigger a SignCertificate.req with
	// certificateType: ChargePointCertificate."
	MessageTriggerEnumTypeSignChargePointCertificate MessageTriggerEnumType = "SignChargePointCertificate"
	// MessageTriggerEnumTypeStatusNotification is "StatusNotification": "To
	// trigger SatusNotification.req."
	MessageTriggerEnumTypeStatusNotification MessageTriggerEnumType = "StatusNotification"
)

// IsValid reports whether the value is one of the [MessageTriggerEnumType]
// values in the Security Whitepaper, section 6.16.
func (m MessageTriggerEnumType) IsValid() bool {
	switch m {
	case MessageTriggerEnumTypeBootNotification,
		MessageTriggerEnumTypeLogStatusNotification,
		MessageTriggerEnumTypeFirmwareStatusNotification,
		MessageTriggerEnumTypeHeartbeat,
		MessageTriggerEnumTypeMeterValues,
		MessageTriggerEnumTypeSignChargePointCertificate,
		MessageTriggerEnumTypeStatusNotification:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (m MessageTriggerEnumType) String() string {
	return string(m)
}

// ParseMessageTriggerEnumType returns the [MessageTriggerEnumType] whose value
// is exactly input, as spelled in the Security Whitepaper, section 6.16. The
// match is case-sensitive and input is not trimmed. For example,
// ParseMessageTriggerEnumType("BootNotification") returns
// MessageTriggerEnumTypeBootNotification, but
// ParseMessageTriggerEnumType("bootnotification") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     MessageTriggerEnumType values of section 6.16.
//
// The Section of the error is "Security 6.16".
func ParseMessageTriggerEnumType(input string) (MessageTriggerEnumType, error) {
	return parseEnum[MessageTriggerEnumType](
		input,
		"MessageTriggerEnumType",
		securitySection+"6.16",
	)
}
