package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ConfigurationStatus("")

// ConfigurationStatus represents the result of a ChangeConfiguration request
// as defined in OCPP 1.6.
type ConfigurationStatus string

// ConfigurationStatus enumeration values as defined in OCPP 1.6.
const (
	ConfigurationStatusAccepted       ConfigurationStatus = "Accepted"
	ConfigurationStatusRejected       ConfigurationStatus = "Rejected"
	ConfigurationStatusRebootRequired ConfigurationStatus = "RebootRequired"
	ConfigurationStatusNotSupported   ConfigurationStatus = "NotSupported"
)

// IsValid checks if the ConfigurationStatus value is valid per OCPP 1.6.
func (c ConfigurationStatus) IsValid() bool {
	switch c {
	case ConfigurationStatusAccepted,
		ConfigurationStatusRejected,
		ConfigurationStatusRebootRequired,
		ConfigurationStatusNotSupported:
		return true
	default:
		return false
	}
}

// String returns the string representation of ConfigurationStatus.
func (c ConfigurationStatus) String() string {
	return string(c)
}

// ParseConfigurationStatus returns the ConfigurationStatus whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.22. The match is case-sensitive and
// input is not trimmed. For example, ParseConfigurationStatus("Accepted") returns
// ConfigurationStatusAccepted, but ParseConfigurationStatus("accepted") returns an error.
//
// ParseConfigurationStatus returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the ConfigurationStatus values. This includes an empty input.
func ParseConfigurationStatus(input string) (ConfigurationStatus, error) {
	return parseEnum[ConfigurationStatus](input, "ConfigurationStatus", "7.22")
}
