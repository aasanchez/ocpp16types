package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = FirmwareStatusEnumType("")

// FirmwareStatusEnumType is the enumeration FirmwareStatusEnumType of the
// Security Whitepaper: "Status of a firmware download."
//
// The section also says: "A value with 'Intermediate state' in the description,
// is an intermediate state, update process is not finished. A value with
// 'Failure end state' in the description, is an end state, update process has
// stopped, update failed. A value with 'Successful end state' in the
// description, is an end state, update process has stopped, update successful."
//
// Section 6.8: "FirmwareStatusEnumType is used by:
// SignedFirmwareStatusNotification.req"
//
// It is not the OCPP 1.6 enumeration [FirmwareStatus] (section 7.25), which has
// other values.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 6.8
// FirmwareStatusEnumType.
type FirmwareStatusEnumType string

// [FirmwareStatusEnumType] values, as defined in the Security Whitepaper,
// section 6.8.
const (
	// FirmwareStatusEnumTypeDownloaded is "Downloaded": "Intermediate state.
	// New firmware has been downloaded by Charge Point."
	FirmwareStatusEnumTypeDownloaded FirmwareStatusEnumType = "Downloaded"
	// FirmwareStatusEnumTypeDownloadFailed is "DownloadFailed": "Failure end
	// state. Charge Point failed to download firmware."
	FirmwareStatusEnumTypeDownloadFailed FirmwareStatusEnumType = "DownloadFailed"
	// FirmwareStatusEnumTypeDownloading is "Downloading": "Intermediate state.
	// Firmware is being downloaded."
	FirmwareStatusEnumTypeDownloading FirmwareStatusEnumType = "Downloading"
	// FirmwareStatusEnumTypeDownloadScheduled is "DownloadScheduled":
	// "Intermediate state. Downloading of new firmware has been scheduled."
	FirmwareStatusEnumTypeDownloadScheduled FirmwareStatusEnumType = "DownloadScheduled"
	// FirmwareStatusEnumTypeDownloadPaused is "DownloadPaused": "Intermediate
	// state. Downloading has been paused."
	FirmwareStatusEnumTypeDownloadPaused FirmwareStatusEnumType = "DownloadPaused"
	// FirmwareStatusEnumTypeIdle is "Idle": "Charge Point is not performing
	// firmware update related tasks. Status Idle SHALL only be used as in a
	// SignedFirmwareStatusNotification.req that was triggered by
	// ExtendedTriggerMessage.req."
	FirmwareStatusEnumTypeIdle FirmwareStatusEnumType = "Idle"
	// FirmwareStatusEnumTypeInstallationFailed is "InstallationFailed":
	// "Failure end state. Installation of new firmware has failed."
	FirmwareStatusEnumTypeInstallationFailed FirmwareStatusEnumType = "InstallationFailed"
	// FirmwareStatusEnumTypeInstalling is "Installing": "Intermediate state.
	// Firmware is being installed."
	FirmwareStatusEnumTypeInstalling FirmwareStatusEnumType = "Installing"
	// FirmwareStatusEnumTypeInstalled is "Installed": "Successful end state.
	// New firmware has successfully been installed in Charge Point."
	FirmwareStatusEnumTypeInstalled FirmwareStatusEnumType = "Installed"
	// FirmwareStatusEnumTypeInstallRebooting is "InstallRebooting":
	// "Intermediate state. Charge Point is about to reboot to activate new
	// firmware. This status MAY be omitted if a reboot is an integral part of
	// the installation and cannot be reported separately."
	FirmwareStatusEnumTypeInstallRebooting FirmwareStatusEnumType = "InstallRebooting"
	// FirmwareStatusEnumTypeInstallScheduled is "InstallScheduled":
	// "Intermediate state. Installation of the downloaded firmware is scheduled
	// to take place on installDateTime given in SignedUpdateFirmware.req."
	FirmwareStatusEnumTypeInstallScheduled FirmwareStatusEnumType = "InstallScheduled"
	// FirmwareStatusEnumTypeInstallVerificationFailed is
	// "InstallVerificationFailed": "Failure end state. Verification of the new
	// firmware (e.g. using a checksum or some other means) has failed and
	// installation will not proceed. (Final failure state)"
	FirmwareStatusEnumTypeInstallVerificationFailed FirmwareStatusEnumType = "InstallVerificationFailed"
	// FirmwareStatusEnumTypeInvalidSignature is "InvalidSignature": "Failure
	// end state. The firmware signature is not valid."
	FirmwareStatusEnumTypeInvalidSignature FirmwareStatusEnumType = "InvalidSignature"
	// FirmwareStatusEnumTypeSignatureVerified is "SignatureVerified":
	// "Intermediate state. Provide signature successfully verified."
	FirmwareStatusEnumTypeSignatureVerified FirmwareStatusEnumType = "SignatureVerified"
)

// IsValid reports whether the value is one of the [FirmwareStatusEnumType]
// values in the Security Whitepaper, section 6.8.
func (f FirmwareStatusEnumType) IsValid() bool {
	switch f {
	case FirmwareStatusEnumTypeDownloaded,
		FirmwareStatusEnumTypeDownloadFailed,
		FirmwareStatusEnumTypeDownloading,
		FirmwareStatusEnumTypeDownloadScheduled,
		FirmwareStatusEnumTypeDownloadPaused,
		FirmwareStatusEnumTypeIdle,
		FirmwareStatusEnumTypeInstallationFailed,
		FirmwareStatusEnumTypeInstalling,
		FirmwareStatusEnumTypeInstalled,
		FirmwareStatusEnumTypeInstallRebooting,
		FirmwareStatusEnumTypeInstallScheduled,
		FirmwareStatusEnumTypeInstallVerificationFailed,
		FirmwareStatusEnumTypeInvalidSignature,
		FirmwareStatusEnumTypeSignatureVerified:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (f FirmwareStatusEnumType) String() string {
	return string(f)
}

// ParseFirmwareStatusEnumType returns the [FirmwareStatusEnumType] whose value
// is exactly input, as spelled in the Security Whitepaper, section 6.8. The
// match is case-sensitive and input is not trimmed. For example,
// ParseFirmwareStatusEnumType("Downloaded") returns
// FirmwareStatusEnumTypeDownloaded, but
// ParseFirmwareStatusEnumType("downloaded") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     FirmwareStatusEnumType values of section 6.8.
//
// The Section of the error is "Security 6.8".
func ParseFirmwareStatusEnumType(input string) (FirmwareStatusEnumType, error) {
	return parseEnum[FirmwareStatusEnumType](
		input,
		"FirmwareStatusEnumType",
		securitySection+"6.8",
	)
}
