package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = LogStatusEnumType("")

// LogStatusEnumType is the enumeration LogStatusEnumType of the Security
// Whitepaper.
//
// Section 6.15: "LogStatusEnumType is used by: GetLog.conf"
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 6.15
// LogStatusEnumType.
type LogStatusEnumType string

// [LogStatusEnumType] values, as defined in the Security Whitepaper, section
// 6.15.
const (
	// LogStatusEnumTypeAccepted is "Accepted": "Accepted this log upload. This
	// does not mean the log file is uploaded is successfully, the Charge Point
	// will now start the log file upload."
	LogStatusEnumTypeAccepted LogStatusEnumType = "Accepted"
	// LogStatusEnumTypeRejected is "Rejected": "Log update request rejected."
	LogStatusEnumTypeRejected LogStatusEnumType = "Rejected"
	// LogStatusEnumTypeAcceptedCanceled is "AcceptedCanceled": "Accepted this
	// log upload, but in doing this has canceled an ongoing log file upload."
	LogStatusEnumTypeAcceptedCanceled LogStatusEnumType = "AcceptedCanceled"
)

// IsValid reports whether the value is one of the [LogStatusEnumType] values in
// the Security Whitepaper, section 6.15.
func (l LogStatusEnumType) IsValid() bool {
	switch l {
	case LogStatusEnumTypeAccepted,
		LogStatusEnumTypeRejected,
		LogStatusEnumTypeAcceptedCanceled:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (l LogStatusEnumType) String() string {
	return string(l)
}

// ParseLogStatusEnumType returns the [LogStatusEnumType] whose value is exactly
// input, as spelled in the Security Whitepaper, section 6.15. The match is
// case-sensitive and input is not trimmed. For example,
// ParseLogStatusEnumType("Accepted") returns LogStatusEnumTypeAccepted, but
// ParseLogStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     LogStatusEnumType values of section 6.15.
//
// The Section of the error is "Security 6.15".
func ParseLogStatusEnumType(input string) (LogStatusEnumType, error) {
	return parseEnum[LogStatusEnumType](
		input,
		"LogStatusEnumType",
		securitySection+"6.15",
	)
}
