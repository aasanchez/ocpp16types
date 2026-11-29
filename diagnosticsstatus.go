package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = DiagnosticsStatus("")

// DiagnosticsStatus represents the status of a diagnostics upload
// as defined in OCPP 1.6.
type DiagnosticsStatus string

// DiagnosticsStatus enumeration values as defined in OCPP 1.6.
const (
	DiagnosticsStatusIdle         DiagnosticsStatus = "Idle"
	DiagnosticsStatusUploaded     DiagnosticsStatus = "Uploaded"
	DiagnosticsStatusUploadFailed DiagnosticsStatus = "UploadFailed"
	DiagnosticsStatusUploading    DiagnosticsStatus = "Uploading"
)

// IsValid checks if the DiagnosticsStatus value is valid per OCPP 1.6.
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

// String returns the string representation of DiagnosticsStatus.
func (d DiagnosticsStatus) String() string {
	return string(d)
}

// ParseDiagnosticsStatus returns the DiagnosticsStatus whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.24. The match is case-sensitive and
// input is not trimmed. For example, ParseDiagnosticsStatus("Idle") returns
// DiagnosticsStatusIdle, but ParseDiagnosticsStatus("idle") returns an error.
//
// ParseDiagnosticsStatus returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the DiagnosticsStatus values. This includes an empty input.
func ParseDiagnosticsStatus(input string) (DiagnosticsStatus, error) {
	return parseEnum[DiagnosticsStatus](input, "DiagnosticsStatus", "7.24")
}
