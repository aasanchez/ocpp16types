package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = UpdateFirmwareStatusEnumType("")

// UpdateFirmwareStatusEnumType is the enumeration UpdateFirmwareStatusEnumType
// of the Security Whitepaper.
//
// Section 6.18: "UpdateFirmwareStatusEnumType is used by:
// SignedUpdateFirmware.conf"
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 6.18
// UpdateFirmwareStatusEnumType.
type UpdateFirmwareStatusEnumType string

// [UpdateFirmwareStatusEnumType] values, as defined in the Security Whitepaper,
// section 6.18.
const (
	// UpdateFirmwareStatusEnumTypeAccepted is "Accepted": "Accepted this
	// firmware update request. This does not mean the firmware update is
	// successful, the Charge Point will now start the firmware update process."
	UpdateFirmwareStatusEnumTypeAccepted UpdateFirmwareStatusEnumType = "Accepted"
	// UpdateFirmwareStatusEnumTypeRejected is "Rejected": "Firmware update
	// request rejected."
	UpdateFirmwareStatusEnumTypeRejected UpdateFirmwareStatusEnumType = "Rejected"
	// UpdateFirmwareStatusEnumTypeAcceptedCanceled is "AcceptedCanceled":
	// "Accepted this firmware update request, but in doing this has canceled an
	// ongoing firmware update."
	UpdateFirmwareStatusEnumTypeAcceptedCanceled UpdateFirmwareStatusEnumType = "AcceptedCanceled"
	// UpdateFirmwareStatusEnumTypeInvalidCertificate is "InvalidCertificate":
	// "The certificate is invalid."
	UpdateFirmwareStatusEnumTypeInvalidCertificate UpdateFirmwareStatusEnumType = "InvalidCertificate"
	// UpdateFirmwareStatusEnumTypeRevokedCertificate is "RevokedCertificate":
	// "Failure end state. The Firmware Signing certificate has been revoked."
	UpdateFirmwareStatusEnumTypeRevokedCertificate UpdateFirmwareStatusEnumType = "RevokedCertificate"
)

// IsValid reports whether the value is one of the
// [UpdateFirmwareStatusEnumType] values in the Security Whitepaper, section
// 6.18.
func (u UpdateFirmwareStatusEnumType) IsValid() bool {
	switch u {
	case UpdateFirmwareStatusEnumTypeAccepted,
		UpdateFirmwareStatusEnumTypeRejected,
		UpdateFirmwareStatusEnumTypeAcceptedCanceled,
		UpdateFirmwareStatusEnumTypeInvalidCertificate,
		UpdateFirmwareStatusEnumTypeRevokedCertificate:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (u UpdateFirmwareStatusEnumType) String() string {
	return string(u)
}

// ParseUpdateFirmwareStatusEnumType returns the [UpdateFirmwareStatusEnumType]
// whose value is exactly input, as spelled in the Security Whitepaper, section
// 6.18. The match is case-sensitive and input is not trimmed. For example,
// ParseUpdateFirmwareStatusEnumType("Accepted") returns
// UpdateFirmwareStatusEnumTypeAccepted, but
// ParseUpdateFirmwareStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     UpdateFirmwareStatusEnumType values of section 6.18.
//
// The Section of the error is "Security 6.18".
func ParseUpdateFirmwareStatusEnumType(
	input string,
) (UpdateFirmwareStatusEnumType, error) {
	return parseEnum[UpdateFirmwareStatusEnumType](
		input,
		"UpdateFirmwareStatusEnumType",
		securitySection+"6.18",
	)
}
