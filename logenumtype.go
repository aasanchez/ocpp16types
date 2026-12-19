package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = LogEnumType("")

// LogEnumType is the enumeration LogEnumType of the Security Whitepaper.
//
// Section 6.13: "LogEnumType is used by: GetLog.req"
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 6.13 LogEnumType.
type LogEnumType string

// [LogEnumType] values, as defined in the Security Whitepaper, section 6.13.
const (
	// LogEnumTypeDiagnosticsLog is "DiagnosticsLog": "This contains the field
	// definition of a diagnostics log file"
	LogEnumTypeDiagnosticsLog LogEnumType = "DiagnosticsLog"
	// LogEnumTypeSecurityLog is "SecurityLog": "Sent by the Central System to
	// the Charge Point to request that the Charge Point uploads the security
	// log."
	LogEnumTypeSecurityLog LogEnumType = "SecurityLog"
)

// IsValid reports whether the value is one of the [LogEnumType] values in the
// Security Whitepaper, section 6.13.
func (l LogEnumType) IsValid() bool {
	switch l {
	case LogEnumTypeDiagnosticsLog,
		LogEnumTypeSecurityLog:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (l LogEnumType) String() string {
	return string(l)
}

// ParseLogEnumType returns the [LogEnumType] whose value is exactly input, as
// spelled in the Security Whitepaper, section 6.13. The match is case-sensitive
// and input is not trimmed. For example, ParseLogEnumType("DiagnosticsLog")
// returns LogEnumTypeDiagnosticsLog, but ParseLogEnumType("diagnosticslog")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     LogEnumType values of section 6.13.
//
// The Section of the error is "Security 6.13".
func ParseLogEnumType(input string) (LogEnumType, error) {
	return parseEnum[LogEnumType](
		input,
		"LogEnumType",
		securitySection+"6.13",
	)
}
