package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = DataTransferStatus("")

// DataTransferStatus is the status returned in DataTransfer.conf
// (OCPP 1.6 Edition 2, section 7.23).
type DataTransferStatus string

// DataTransferStatus enumeration values (OCPP 1.6 Edition 2, section 7.23).
const (
	// DataTransferStatusAccepted means the message has been accepted and the
	// contained request is accepted.
	DataTransferStatusAccepted DataTransferStatus = "Accepted"
	// DataTransferStatusRejected means the message has been accepted but the
	// contained request is rejected.
	DataTransferStatusRejected DataTransferStatus = "Rejected"
	// DataTransferStatusUnknownMessageId means the message could not be
	// interpreted due to unknown messageId string.
	DataTransferStatusUnknownMessageId DataTransferStatus = "UnknownMessageId"
	// DataTransferStatusUnknownVendorId means the message could not be
	// interpreted due to unknown vendorId string.
	//
	// The wire value is "UnknownVendorId", as defined in section 7.23 and in
	// the official DataTransferResponse JSON schema. The prose of section 4.3
	// writes 'UnknownVendor'; the enumeration in section 7.23 is the
	// definition of the value.
	DataTransferStatusUnknownVendorId DataTransferStatus = "UnknownVendorId"
)

// IsValid reports whether d is one of the values defined in OCPP 1.6
// Edition 2, section 7.23. The comparison is case-sensitive.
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

// String returns the string representation of DataTransferStatus.
func (d DataTransferStatus) String() string {
	return string(d)
}
