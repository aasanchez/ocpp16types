package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = FirmwareStatus("")

// FirmwareStatus is the OCPP 1.6 enumeration FirmwareStatus: "Status of a
// firmware download as reported in FirmwareStatusNotification.req."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.25 FirmwareStatus.
type FirmwareStatus string

// [FirmwareStatus] values, as defined in OCPP 1.6 Edition 2, section 7.25.
const (
	// FirmwareStatusDownloaded is "Downloaded": "New firmware has been
	// downloaded by Charge Point."
	FirmwareStatusDownloaded FirmwareStatus = "Downloaded"
	// FirmwareStatusDownloadFailed is "DownloadFailed": "Charge point
	// failed to download firmware."
	FirmwareStatusDownloadFailed FirmwareStatus = "DownloadFailed"
	// FirmwareStatusDownloading is "Downloading": "Firmware is being
	// downloaded."
	FirmwareStatusDownloading FirmwareStatus = "Downloading"
	// FirmwareStatusIdle is "Idle": "Charge Point is not performing
	// firmware update related tasks. Status Idle SHALL only be used as
	// in a FirmwareStatusNotification.req that was triggered by a
	// TriggerMessage.req"
	FirmwareStatusIdle FirmwareStatus = "Idle"
	// FirmwareStatusInstallationFailed is "InstallationFailed":
	// "Installation of new firmware has failed."
	FirmwareStatusInstallationFailed FirmwareStatus = "InstallationFailed"
	// FirmwareStatusInstalling is "Installing": "Firmware is being
	// installed."
	FirmwareStatusInstalling FirmwareStatus = "Installing"
	// FirmwareStatusInstalled is "Installed": "New firmware has
	// successfully been installed in charge point."
	FirmwareStatusInstalled FirmwareStatus = "Installed"
)

// IsValid reports whether the value is one of the [FirmwareStatus] values in
// OCPP 1.6 Edition 2, section 7.25.
func (f FirmwareStatus) IsValid() bool {
	switch f {
	case FirmwareStatusDownloaded,
		FirmwareStatusDownloadFailed,
		FirmwareStatusDownloading,
		FirmwareStatusIdle,
		FirmwareStatusInstallationFailed,
		FirmwareStatusInstalling,
		FirmwareStatusInstalled:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (f FirmwareStatus) String() string {
	return string(f)
}

// ParseFirmwareStatus returns the [FirmwareStatus] whose value is exactly
// input, as spelled in OCPP 1.6 Edition 2, section 7.25. The match is
// case-sensitive and input is not trimmed. For example,
// ParseFirmwareStatus("Downloaded") returns FirmwareStatusDownloaded, but
// ParseFirmwareStatus("downloaded") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     FirmwareStatus values of section 7.25.
func ParseFirmwareStatus(input string) (FirmwareStatus, error) {
	return parseEnum[FirmwareStatus](input, "FirmwareStatus", "7.25")
}
