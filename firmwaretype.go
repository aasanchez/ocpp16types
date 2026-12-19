package ocpp16types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*FirmwareType)(nil)

// Maximum lengths of the string fields of [FirmwareType] (section 6.9).
const (
	firmwareLocationMax           = 512
	firmwareSigningCertificateMax = 5500
	firmwareSignatureMax          = 800
)

// firmwareTypeSection is the Section of the rules of [FirmwareType].
const firmwareTypeSection = securitySection + "6.9"

// FirmwareTypeFields holds the fields of a [FirmwareType] (Security
// Whitepaper section 6.9). Build DateTime values with [NewDateTime];
// [NewFirmwareType] checks the lengths of the string fields.
type FirmwareTypeFields struct {
	// Location is location, string[0..512], 1..1. Spec: "Required. URI
	// defining the origin of the firmware."
	Location string
	// RetrieveDateTime is retrieveDateTime, dateTime, 1..1. Spec:
	// "Required. Date and time at which the firmware shall be retrieved."
	// Always set it. The zero DateTime is the valid value
	// 0001-01-01T00:00:00Z, so NewFirmwareType cannot tell that it is
	// missing.
	RetrieveDateTime DateTime
	// InstallDateTime is installDateTime, dateTime, 0..1. Spec: "Optional.
	// Date and time at which the firmware shall be installed." Set it to
	// nil to leave the field absent.
	InstallDateTime *DateTime
	// SigningCertificate is signingCertificate, string[0..5500], 1..1.
	// Spec: "Required. Certificate with which the firmware was signed. PEM
	// encoded X.509 certificate."
	SigningCertificate string
	// Signature is signature, string[0..800], 1..1. Spec: "Required.
	// Base64 encoded firmware signature."
	Signature string
}

// FirmwareType is the FirmwareType class of the Security Whitepaper
// (section 6.9): "Represents a copy of the firmware that can be
// loaded/updated on the Charge Point." SignedUpdateFirmware.req uses it.
//
// Fields: location (string[0..512], 1..1), retrieveDateTime (dateTime,
// 1..1), installDateTime (dateTime, 0..1), signingCertificate
// (string[0..5500], 1..1) and signature (string[0..800], 1..1).
//
// Do not compare two FirmwareType values with ==. FirmwareType keeps the
// optional field as a pointer to a private copy, so == compares the
// pointers. Compare the accessors one by one instead.
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 6.9
// FirmwareType.
type FirmwareType struct {
	location           string
	retrieveDateTime   DateTime
	installDateTime    *DateTime // Optional
	signingCertificate string
	signature          string
}

// NewFirmwareType creates a new [FirmwareType] from fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// a field breaks (see [ValidationErrors]). Each one wraps [ErrInvalidValue]
// and has the Type "string". The rules:
//   - location: string[0..512], counted in characters (section 6.9).
//   - signingCertificate: string[0..5500] (section 6.9).
//   - signature: string[0..800] (section 6.9).
//   - Each field: "Only printable ASCII allowed." (OCPP 1.6 section 2.2),
//     because the whitepaper does not define string. signingCertificate
//     also accepts the line breaks CR and LF: it is a PEM encoded
//     certificate (requirement A00.FR.507, whitepaper section 2.6.1).
//
// An empty string is valid: the field types allow a length of 0. Not
// checked, because they are not rules of a field type: that location is a
// URI, that signingCertificate is a PEM encoded X.509 certificate, and that
// signature is Base64.
func NewFirmwareType(fields FirmwareTypeFields) (FirmwareType, error) {
	err := errors.Join(
		checkString(
			"location",
			fields.Location,
			firmwareLocationMax,
			firmwareTypeSection,
		),
		checkPEMString(
			"signingCertificate",
			fields.SigningCertificate,
			firmwareSigningCertificateMax,
			firmwareTypeSection,
		),
		checkString(
			"signature",
			fields.Signature,
			firmwareSignatureMax,
			firmwareTypeSection,
		),
	)
	if err != nil {
		return FirmwareType{}, err
	}

	return FirmwareType{
		location:           fields.Location,
		retrieveDateTime:   fields.RetrieveDateTime,
		installDateTime:    copyPointer(fields.InstallDateTime),
		signingCertificate: fields.SigningCertificate,
		signature:          fields.Signature,
	}, nil
}

// Location returns location (section 6.9). Spec: "URI defining the origin
// of the firmware."
func (f FirmwareType) Location() string {
	return f.location
}

// RetrieveDateTime returns retrieveDateTime (section 6.9). Spec: "Date and
// time at which the firmware shall be retrieved."
func (f FirmwareType) RetrieveDateTime() DateTime {
	return f.retrieveDateTime
}

// InstallDateTime returns a copy of installDateTime (section 6.9), or nil
// if the field is absent. Spec: "Date and time at which the firmware shall
// be installed."
func (f FirmwareType) InstallDateTime() *DateTime {
	return copyPointer(f.installDateTime)
}

// SigningCertificate returns signingCertificate (section 6.9). Spec:
// "Certificate with which the firmware was signed. PEM encoded X.509
// certificate."
func (f FirmwareType) SigningCertificate() string {
	return f.signingCertificate
}

// Signature returns signature (section 6.9). Spec: "Base64 encoded
// firmware signature."
func (f FirmwareType) Signature() string {
	return f.signature
}

// String returns a text form of the [FirmwareType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. The
// certificate and the signature show only their length, because they are
// long. For example:
//
//	FirmwareType{location: https://example.com/fw.bin,
//	retrieveDateTime: 2025-01-02T15:04:05Z,
//	signingCertificate: 1200 chars, signature: 88 chars}
//
// (shown here on three lines; String returns one line).
//
// The format may change between releases; do not parse it.
func (f FirmwareType) String() string {
	result := "FirmwareType{location: " + f.location +
		", retrieveDateTime: " + f.retrieveDateTime.String()

	if f.installDateTime != nil {
		result += ", installDateTime: " + f.installDateTime.String()
	}

	return result +
		", signingCertificate: " + charCount(f.signingCertificate) +
		", signature: " + charCount(f.signature) + "}"
}
