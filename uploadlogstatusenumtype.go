package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = UploadLogStatusEnumType("")

// UploadLogStatusEnumType is the enumeration UploadLogStatusEnumType of the
// Security Whitepaper.
//
// Section 6.19: "UploadLogStatusEnumType is used by: LogStatusNotification.req"
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 6.19
// UploadLogStatusEnumType.
type UploadLogStatusEnumType string

// [UploadLogStatusEnumType] values, as defined in the Security Whitepaper,
// section 6.19.
const (
	// UploadLogStatusEnumTypeBadMessage is "BadMessage": "A badly formatted
	// packet or other protocol incompatibility was detected."
	UploadLogStatusEnumTypeBadMessage UploadLogStatusEnumType = "BadMessage"
	// UploadLogStatusEnumTypeIdle is "Idle": "The Charge Point is not uploading
	// a log file. Idle SHALL only be used when the message was triggered by a
	// ExtendedTriggerMessage.req."
	UploadLogStatusEnumTypeIdle UploadLogStatusEnumType = "Idle"
	// UploadLogStatusEnumTypeNotSupportedOperation is "NotSupportedOperation":
	// "The server does not support the operation"
	UploadLogStatusEnumTypeNotSupportedOperation UploadLogStatusEnumType = "NotSupportedOperation"
	// UploadLogStatusEnumTypePermissionDenied is "PermissionDenied":
	// "Insufficient permissions to perform the operation."
	UploadLogStatusEnumTypePermissionDenied UploadLogStatusEnumType = "PermissionDenied"
	// UploadLogStatusEnumTypeUploaded is "Uploaded": "File has been uploaded
	// successfully."
	UploadLogStatusEnumTypeUploaded UploadLogStatusEnumType = "Uploaded"
	// UploadLogStatusEnumTypeUploadFailure is "UploadFailure": "Failed to
	// upload the requested file."
	UploadLogStatusEnumTypeUploadFailure UploadLogStatusEnumType = "UploadFailure"
	// UploadLogStatusEnumTypeUploading is "Uploading": "File is being
	// uploaded."
	UploadLogStatusEnumTypeUploading UploadLogStatusEnumType = "Uploading"
)

// IsValid reports whether the value is one of the [UploadLogStatusEnumType]
// values in the Security Whitepaper, section 6.19.
func (u UploadLogStatusEnumType) IsValid() bool {
	switch u {
	case UploadLogStatusEnumTypeBadMessage,
		UploadLogStatusEnumTypeIdle,
		UploadLogStatusEnumTypeNotSupportedOperation,
		UploadLogStatusEnumTypePermissionDenied,
		UploadLogStatusEnumTypeUploaded,
		UploadLogStatusEnumTypeUploadFailure,
		UploadLogStatusEnumTypeUploading:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (u UploadLogStatusEnumType) String() string {
	return string(u)
}

// ParseUploadLogStatusEnumType returns the [UploadLogStatusEnumType] whose
// value is exactly input, as spelled in the Security Whitepaper, section 6.19.
// The match is case-sensitive and input is not trimmed. For example,
// ParseUploadLogStatusEnumType("BadMessage") returns
// UploadLogStatusEnumTypeBadMessage, but
// ParseUploadLogStatusEnumType("badmessage") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     UploadLogStatusEnumType values of section 6.19.
//
// The Section of the error is "Security 6.19".
func ParseUploadLogStatusEnumType(
	input string,
) (UploadLogStatusEnumType, error) {
	return parseEnum[UploadLogStatusEnumType](
		input,
		"UploadLogStatusEnumType",
		securitySection+"6.19",
	)
}
