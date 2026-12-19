package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*LogParametersType)(nil)

// logRemoteLocationMax is the maximum length of remoteLocation of
// [LogParametersType] (section 6.14).
const logRemoteLocationMax = 512

// LogParametersTypeFields holds the fields of a [LogParametersType]
// (Security Whitepaper section 6.14). Build DateTime values with
// [NewDateTime]; [NewLogParametersType] checks the length of
// remoteLocation.
type LogParametersTypeFields struct {
	// RemoteLocation is remoteLocation, string[0..512], 1..1. Spec:
	// "Required. The URL of the location at the remote system where the
	// log should be stored."
	RemoteLocation string
	// OldestTimestamp is oldestTimestamp, dateTime, 0..1. Spec: "Optional.
	// This contains the date and time of the oldest logging information to
	// include in the diagnostics." Set it to nil to leave the field absent.
	OldestTimestamp *DateTime
	// LatestTimestamp is latestTimestamp, dateTime, 0..1. Spec: "Optional.
	// This contains the date and time of the latest logging information to
	// include in the diagnostics." Set it to nil to leave the field absent.
	LatestTimestamp *DateTime
}

// LogParametersType is the LogParametersType class of the Security
// Whitepaper (section 6.14): "Class for detailed information the retrieval
// of logging entries." GetLog.req uses it.
//
// Fields: remoteLocation (string[0..512], 1..1), oldestTimestamp
// (dateTime, 0..1) and latestTimestamp (dateTime, 0..1).
//
// Do not compare two LogParametersType values with ==. LogParametersType
// keeps each optional field as a pointer to a private copy, so ==
// compares the pointers. Compare the accessors one by one instead.
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 6.14
// LogParametersType.
type LogParametersType struct {
	remoteLocation  string
	oldestTimestamp *DateTime // Optional
	latestTimestamp *DateTime // Optional
}

// NewLogParametersType creates a new [LogParametersType] from fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// remoteLocation breaks (see [ValidationErrors]). Each one wraps
// [ErrInvalidValue] and has the Type "string". The rules:
//   - At most 512 characters: its field type is string[0..512] (section
//     6.14). The Rule is the field type.
//   - Only printable ASCII (OCPP 1.6 section 2.2), because the whitepaper
//     does not define string.
//
// An empty remoteLocation is valid: the field type allows a length of 0.
// Not checked, because section 6.14 states no rule for them: that
// remoteLocation is a URL, and that oldestTimestamp is not after
// latestTimestamp.
func NewLogParametersType(
	fields LogParametersTypeFields,
) (LogParametersType, error) {
	err := checkString(
		"remoteLocation",
		fields.RemoteLocation,
		logRemoteLocationMax,
		securitySection+"6.14",
	)
	if err != nil {
		return LogParametersType{}, err
	}

	return LogParametersType{
		remoteLocation:  fields.RemoteLocation,
		oldestTimestamp: copyPointer(fields.OldestTimestamp),
		latestTimestamp: copyPointer(fields.LatestTimestamp),
	}, nil
}

// RemoteLocation returns remoteLocation (section 6.14). Spec: "The URL of
// the location at the remote system where the log should be stored."
func (l LogParametersType) RemoteLocation() string {
	return l.remoteLocation
}

// OldestTimestamp returns a copy of oldestTimestamp (section 6.14), or nil
// if the field is absent. Spec: "This contains the date and time of the
// oldest logging information to include in the diagnostics."
func (l LogParametersType) OldestTimestamp() *DateTime {
	return copyPointer(l.oldestTimestamp)
}

// LatestTimestamp returns a copy of latestTimestamp (section 6.14), or nil
// if the field is absent. Spec: "This contains the date and time of the
// latest logging information to include in the diagnostics."
func (l LogParametersType) LatestTimestamp() *DateTime {
	return copyPointer(l.latestTimestamp)
}

// String returns a text form of the [LogParametersType] for debugging. It
// lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	LogParametersType{remoteLocation: ftp://example.com/logs,
//	oldestTimestamp: 2025-01-02T15:04:05Z}
//
// (shown here on two lines; String returns one line).
//
// The format may change between releases; do not parse it.
func (l LogParametersType) String() string {
	result := "LogParametersType{remoteLocation: " + l.remoteLocation

	if l.oldestTimestamp != nil {
		result += ", oldestTimestamp: " + l.oldestTimestamp.String()
	}

	if l.latestTimestamp != nil {
		result += ", latestTimestamp: " + l.latestTimestamp.String()
	}

	return result + "}"
}
