package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = FirmwareStatus("")

// FirmwareStatus represents the status of a firmware download or installation
// as defined in OCPP 1.6.
type FirmwareStatus string

// FirmwareStatus enumeration values as defined in OCPP 1.6.
const (
	FirmwareStatusDownloaded         FirmwareStatus = "Downloaded"
	FirmwareStatusDownloadFailed     FirmwareStatus = "DownloadFailed"
	FirmwareStatusDownloading        FirmwareStatus = "Downloading"
	FirmwareStatusIdle               FirmwareStatus = "Idle"
	FirmwareStatusInstallationFailed FirmwareStatus = "InstallationFailed"
	FirmwareStatusInstalling         FirmwareStatus = "Installing"
	FirmwareStatusInstalled          FirmwareStatus = "Installed"
)

// IsValid checks if the FirmwareStatus value is valid per OCPP 1.6.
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

// String returns the string representation of FirmwareStatus.
func (f FirmwareStatus) String() string {
	return string(f)
}

// ParseFirmwareStatus returns the FirmwareStatus whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.25. The match is case-sensitive and
// input is not trimmed. For example, ParseFirmwareStatus("Downloaded") returns
// FirmwareStatusDownloaded, but ParseFirmwareStatus("downloaded") returns an error.
//
// ParseFirmwareStatus returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the FirmwareStatus values. This includes an empty input.
func ParseFirmwareStatus(input string) (FirmwareStatus, error) {
	return parseEnum[FirmwareStatus](input, "FirmwareStatus", "7.25")
}
