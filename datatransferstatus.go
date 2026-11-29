package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = DataTransferStatus("")

// DataTransferStatus is the OCPP 1.6 enumeration DataTransferStatus: "Status
// in DataTransfer.conf."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.23 DataTransferStatus.
type DataTransferStatus string

// [DataTransferStatus] values, as defined in OCPP 1.6 Edition 2, section 7.23.
const (
	// DataTransferStatusAccepted is "Accepted": "Message has been
	// accepted and the contained request is accepted."
	DataTransferStatusAccepted DataTransferStatus = "Accepted"
	// DataTransferStatusRejected is "Rejected": "Message has been
	// accepted but the contained request is rejected."
	DataTransferStatusRejected DataTransferStatus = "Rejected"
	// DataTransferStatusUnknownMessageId is "UnknownMessageId": "Message
	// could not be interpreted due to unknown messageId string."
	DataTransferStatusUnknownMessageId DataTransferStatus = "UnknownMessageId"
	// DataTransferStatusUnknownVendorId is "UnknownVendorId": "Message
	// could not be interpreted due to unknown vendorId string."
	//
	// The wire value is "UnknownVendorId", as defined in section 7.23
	// and in the official DataTransferResponse JSON schema. The prose of
	// section 4.3 writes 'UnknownVendor'; the enumeration in section
	// 7.23 is the definition of the value.
	DataTransferStatusUnknownVendorId DataTransferStatus = "UnknownVendorId"
)

// IsValid reports whether the value is one of the [DataTransferStatus] values
// in OCPP 1.6 Edition 2, section 7.23.
func (d DataTransferStatus) IsValid() bool {
	switch d {
	case DataTransferStatusAccepted,
		DataTransferStatusRejected,
		DataTransferStatusUnknownMessageId,
		DataTransferStatusUnknownVendorId:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (d DataTransferStatus) String() string {
	return string(d)
}

// ParseDataTransferStatus returns the [DataTransferStatus] whose value is
// exactly input, as spelled in OCPP 1.6 Edition 2, section 7.23. The match is
// case-sensitive and input is not trimmed. For example,
// ParseDataTransferStatus("Accepted") returns DataTransferStatusAccepted, but
// ParseDataTransferStatus("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     DataTransferStatus values of section 7.23.
func ParseDataTransferStatus(input string) (DataTransferStatus, error) {
	return parseEnum[DataTransferStatus](input, "DataTransferStatus", "7.23")
}
