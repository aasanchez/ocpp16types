package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = DiagnosticsStatus("")

// DiagnosticsStatus is the OCPP 1.6 enumeration DiagnosticsStatus: "Status in
// DiagnosticsStatusNotification.req."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.24 DiagnosticsStatus.
type DiagnosticsStatus string

// [DiagnosticsStatus] values, as defined in OCPP 1.6 Edition 2, section 7.24.
const (
	// DiagnosticsStatusIdle is "Idle": "Charge Point is not performing
	// diagnostics related tasks. Status Idle SHALL only be used as in a
	// DiagnosticsStatusNotification.req that was triggered by a
	// TriggerMessage.req"
	DiagnosticsStatusIdle DiagnosticsStatus = "Idle"
	// DiagnosticsStatusUploaded is "Uploaded": "Diagnostics information
	// has been uploaded."
	DiagnosticsStatusUploaded DiagnosticsStatus = "Uploaded"
	// DiagnosticsStatusUploadFailed is "UploadFailed": "Uploading of
	// diagnostics failed."
	DiagnosticsStatusUploadFailed DiagnosticsStatus = "UploadFailed"
	// DiagnosticsStatusUploading is "Uploading": "File is being
	// uploaded."
	DiagnosticsStatusUploading DiagnosticsStatus = "Uploading"
)

// IsValid reports whether the value is one of the [DiagnosticsStatus] values in
// OCPP 1.6 Edition 2, section 7.24.
func (d DiagnosticsStatus) IsValid() bool {
	switch d {
	case DiagnosticsStatusIdle,
		DiagnosticsStatusUploaded,
		DiagnosticsStatusUploadFailed,
		DiagnosticsStatusUploading:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (d DiagnosticsStatus) String() string {
	return string(d)
}

// ParseDiagnosticsStatus returns the [DiagnosticsStatus] whose value is exactly
// input, as spelled in OCPP 1.6 Edition 2, section 7.24. The match is
// case-sensitive and input is not trimmed. For example,
// ParseDiagnosticsStatus("Idle") returns DiagnosticsStatusIdle, but
// ParseDiagnosticsStatus("idle") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     DiagnosticsStatus values of section 7.24.
func ParseDiagnosticsStatus(input string) (DiagnosticsStatus, error) {
	return parseEnum[DiagnosticsStatus](input, "DiagnosticsStatus", "7.24")
}
