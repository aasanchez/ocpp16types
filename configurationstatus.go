package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ConfigurationStatus("")

// ConfigurationStatus is the OCPP 1.6 enumeration ConfigurationStatus:
// "Status in ChangeConfiguration.conf."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.22 ConfigurationStatus.
type ConfigurationStatus string

// [ConfigurationStatus] values, as defined in OCPP 1.6 Edition 2, section 7.22.
const (
	// ConfigurationStatusAccepted is "Accepted": "Configuration key is
	// supported and setting has been changed."
	ConfigurationStatusAccepted ConfigurationStatus = "Accepted"
	// ConfigurationStatusRejected is "Rejected": "Configuration key is
	// supported, but setting could not be changed."
	ConfigurationStatusRejected ConfigurationStatus = "Rejected"
	// ConfigurationStatusRebootRequired is "RebootRequired":
	// "Configuration key is supported and setting has been changed, but
	// change will be available after reboot (Charge Point will not
	// reboot itself)"
	ConfigurationStatusRebootRequired ConfigurationStatus = "RebootRequired"
	// ConfigurationStatusNotSupported is "NotSupported": "Configuration
	// key is not supported."
	ConfigurationStatusNotSupported ConfigurationStatus = "NotSupported"
)

// IsValid reports whether the value is one of the [ConfigurationStatus] values
// in OCPP 1.6 Edition 2, section 7.22.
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

// String returns the value as written in the spec.
func (c ConfigurationStatus) String() string {
	return string(c)
}

// ParseConfigurationStatus returns the [ConfigurationStatus] whose value is
// exactly input, as spelled in OCPP 1.6 Edition 2, section 7.22. The match is
// case-sensitive and input is not trimmed. For example,
// ParseConfigurationStatus("Accepted") returns ConfigurationStatusAccepted, but
// ParseConfigurationStatus("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ConfigurationStatus values of section 7.22.
func ParseConfigurationStatus(input string) (ConfigurationStatus, error) {
	return parseEnum[ConfigurationStatus](input, "ConfigurationStatus", "7.22")
}
