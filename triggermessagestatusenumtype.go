package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = TriggerMessageStatusEnumType("")

// TriggerMessageStatusEnumType is the enumeration TriggerMessageStatusEnumType
// of the Security Whitepaper.
//
// Section 6.17: "TriggerMessageStatusEnumType is used by:
// ExtendedTriggerMessage.conf"
//
// It is not the OCPP 1.6 enumeration [TriggerMessageStatus] (section 7.44),
// which has other values.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 6.17
// TriggerMessageStatusEnumType.
type TriggerMessageStatusEnumType string

// [TriggerMessageStatusEnumType] values, as defined in the Security Whitepaper,
// section 6.17.
const (
	// TriggerMessageStatusEnumTypeAccepted is "Accepted": "Requested message
	// will be sent."
	TriggerMessageStatusEnumTypeAccepted TriggerMessageStatusEnumType = "Accepted"
	// TriggerMessageStatusEnumTypeRejected is "Rejected": "Requested message
	// will not be sent."
	TriggerMessageStatusEnumTypeRejected TriggerMessageStatusEnumType = "Rejected"
	// TriggerMessageStatusEnumTypeNotImplemented is "NotImplemented":
	// "Requested message cannot be sent because it is either not implemented or
	// unknown."
	TriggerMessageStatusEnumTypeNotImplemented TriggerMessageStatusEnumType = "NotImplemented"
)

// IsValid reports whether the value is one of the
// [TriggerMessageStatusEnumType] values in the Security Whitepaper, section
// 6.17.
func (t TriggerMessageStatusEnumType) IsValid() bool {
	switch t {
	case TriggerMessageStatusEnumTypeAccepted,
		TriggerMessageStatusEnumTypeRejected,
		TriggerMessageStatusEnumTypeNotImplemented:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (t TriggerMessageStatusEnumType) String() string {
	return string(t)
}

// ParseTriggerMessageStatusEnumType returns the [TriggerMessageStatusEnumType]
// whose value is exactly input, as spelled in the Security Whitepaper, section
// 6.17. The match is case-sensitive and input is not trimmed. For example,
// ParseTriggerMessageStatusEnumType("Accepted") returns
// TriggerMessageStatusEnumTypeAccepted, but
// ParseTriggerMessageStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     TriggerMessageStatusEnumType values of section 6.17.
//
// The Section of the error is "Security 6.17".
func ParseTriggerMessageStatusEnumType(
	input string,
) (TriggerMessageStatusEnumType, error) {
	return parseEnum[TriggerMessageStatusEnumType](
		input,
		"TriggerMessageStatusEnumType",
		securitySection+"6.17",
	)
}
