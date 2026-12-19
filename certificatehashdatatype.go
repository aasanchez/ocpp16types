package ocpp16types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*CertificateHashDataType)(nil)

// certificateHashDataSection is the Section of the rules of
// [CertificateHashDataType].
const certificateHashDataSection = securitySection + "6.1"

// Rules of [CertificateHashDataType] (section 6.1), in the spec text.
const (
	hashAlgorithmRule = "Required. Used algorithms for the hashes provided."
	hexBinaryRule     = "The hash is represented in hexbinary format " +
		"(i.e. each byte is represented by 2 hexadecimal digits)."
	serialNumberHexRule = "Required. The serial number as a hexadecimal " +
		"string without leading zeroes (and without the prefix 0x)."
	serialNumberZeroesRule = "The string shall not have any leading zeroes."
)

const (
	// hexDigitsPerByte is the number of hexadecimal digits of one byte in
	// hexbinary format (section 6.1).
	hexDigitsPerByte = 2
	// noRemainder is the remainder of an even number of digits.
	noRemainder = 0
	// oneDigit is the length of a serial number that cannot have a
	// leading zero, such as "0".
	oneDigit = 1
	// firstChar is the index of the first character of a string.
	firstChar = 0
)

// CertificateHashDataTypeFields holds the fields of a
// [CertificateHashDataType] (Security Whitepaper section 6.1). Build each
// field with its own constructor ([ParseHashAlgorithmEnumType],
// [NewCiString128Type], [NewCiString40Type]);
// [NewCertificateHashDataType] checks them.
type CertificateHashDataTypeFields struct {
	// HashAlgorithm is hashAlgorithm, [HashAlgorithmEnumType], 1..1. Spec:
	// "Required. Used algorithms for the hashes provided."
	HashAlgorithm HashAlgorithmEnumType
	// IssuerNameHash is issuerNameHash, [CiString128Type], 1..1. Spec:
	// "Required. The hash of the issuer's distinguished name (DN), that
	// must be calculated over the DER encoding of the issuer's name field
	// in the certificate being checked. The hash is represented in
	// hexbinary format (i.e. each byte is represented by 2 hexadecimal
	// digits)."
	IssuerNameHash CiString128Type
	// IssuerKeyHash is issuerKeyHash, [CiString128Type], 1..1. Spec:
	// "Required. The hash of the DER encoded public key: the value
	// (excluding tag and length) of the subject public key field in the
	// issuer's certificate. The hash is represented in hexbinary format
	// (i.e. each byte is represented by 2 hexadecimal digits)."
	IssuerKeyHash CiString128Type
	// SerialNumber is serialNumber, [CiString40Type], 1..1. Spec:
	// "Required. The serial number as a hexadecimal string without leading
	// zeroes (and without the prefix 0x). For example: the serial number
	// with decimal value 4095 will be represented as 'FFF'."
	SerialNumber CiString40Type
}

// CertificateHashDataType is the CertificateHashDataType class of the
// Security Whitepaper (section 6.1). It identifies a certificate by the
// hashes of its issuer and its serial number, as in OCSP (RFC 6960).
// Section 6.1: "CertificateHashDataType is used by: DeleteCertificate.req,
// GetInstalledCertificateIds.conf"
//
// Fields: hashAlgorithm ([HashAlgorithmEnumType], 1..1), issuerNameHash
// ([CiString128Type], 1..1), issuerKeyHash ([CiString128Type], 1..1) and
// serialNumber ([CiString40Type], 1..1).
//
// The hashes and the serial number are case insensitive CiStrings, so the
// == operator, which compares case-sensitively, can report two values for
// the same certificate as different. Compare hashAlgorithm with ==, and
// the other three fields with their Equal methods, such as
// [CiString40Type.Equal]: "FFF" and "fff" are the same serial number.
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 6.1
// CertificateHashDataType.
type CertificateHashDataType struct {
	hashAlgorithm  HashAlgorithmEnumType
	issuerNameHash CiString128Type
	issuerKeyHash  CiString128Type
	serialNumber   CiString40Type
}

// NewCertificateHashDataType creates a new [CertificateHashDataType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). The rules of section 6.1:
//   - hashAlgorithm is "Required": an empty value wraps [ErrEmptyValue].
//     A value that is not a [HashAlgorithmEnumType] value (section 6.12)
//     wraps [ErrInvalidValue].
//   - issuerNameHash and issuerKeyHash: "The hash is represented in
//     hexbinary format (i.e. each byte is represented by 2 hexadecimal
//     digits)." Each character must be 0-9, a-f or A-F, and the number of
//     digits must be even. The error wraps [ErrInvalidValue].
//   - serialNumber: "a hexadecimal string without leading zeroes (and
//     without the prefix 0x)". Each character must be 0-9, a-f or A-F,
//     which also excludes the prefix 0x. The error wraps
//     [ErrInvalidValue].
//   - serialNumber: "The string shall not have any leading zeroes." A
//     value of two or more digits must not start with 0; the serial number
//     0 is "0". The error wraps [ErrInvalidValue].
//
// An empty issuerNameHash, issuerKeyHash or serialNumber is not checked:
// a CiString can be empty, and section 6.1 states no minimum length. Not
// checked either: that the length of a hash matches hashAlgorithm, and
// that the hashes are those of the certificate.
func NewCertificateHashDataType(
	fields CertificateHashDataTypeFields,
) (CertificateHashDataType, error) {
	err := errors.Join(
		requiredEnum(
			"hashAlgorithm",
			"HashAlgorithmEnumType",
			fields.HashAlgorithm,
			hashAlgorithmRule,
			certificateHashDataSection,
			securitySection+"6.12",
		),
		checkHexBinary("issuerNameHash", fields.IssuerNameHash.Value()),
		checkHexBinary("issuerKeyHash", fields.IssuerKeyHash.Value()),
		checkSerialNumber(fields.SerialNumber.Value()),
	)
	if err != nil {
		return CertificateHashDataType{}, err
	}

	return CertificateHashDataType{
		hashAlgorithm:  fields.HashAlgorithm,
		issuerNameHash: fields.IssuerNameHash,
		issuerKeyHash:  fields.IssuerKeyHash,
		serialNumber:   fields.SerialNumber,
	}, nil
}

// checkHexBinary checks that value, a hash of field, is in hexbinary
// format (section 6.1): only hexadecimal digits, two for each byte.
func checkHexBinary(field, value string) error {
	if isHex(value) && len(value)%hexDigitsPerByte == noRemainder {
		return nil
	}

	return invalidValue(
		field,
		"CiString128Type",
		value,
		hexBinaryRule,
		certificateHashDataSection,
	)
}

// checkSerialNumber checks the two rules of serialNumber (section 6.1): a
// hexadecimal string, and no leading zeroes.
func checkSerialNumber(value string) error {
	const field, ocppType = "serialNumber", "CiString40Type"

	var errs []error

	if !isHex(value) {
		errs = append(errs, invalidValue(
			field,
			ocppType,
			value,
			serialNumberHexRule,
			certificateHashDataSection,
		))
	}

	if len(value) > oneDigit && value[firstChar] == '0' {
		errs = append(errs, invalidValue(
			field,
			ocppType,
			value,
			serialNumberZeroesRule,
			certificateHashDataSection,
		))
	}

	return errors.Join(errs...)
}

// isHex reports whether every byte of value is a hexadecimal digit: 0-9,
// a-f or A-F. It reports true for the empty string.
func isHex(value string) bool {
	for i := range len(value) {
		switch char := value[i]; {
		case char >= '0' && char <= '9',
			char >= 'a' && char <= 'f',
			char >= 'A' && char <= 'F':
		default:
			return false
		}
	}

	return true
}

// HashAlgorithm returns hashAlgorithm (section 6.1). Spec: "Used
// algorithms for the hashes provided."
func (c CertificateHashDataType) HashAlgorithm() HashAlgorithmEnumType {
	return c.hashAlgorithm
}

// IssuerNameHash returns issuerNameHash (section 6.1). Spec: "The hash of
// the issuer's distinguished name (DN), that must be calculated over the
// DER encoding of the issuer's name field in the certificate being
// checked."
func (c CertificateHashDataType) IssuerNameHash() CiString128Type {
	return c.issuerNameHash
}

// IssuerKeyHash returns issuerKeyHash (section 6.1). Spec: "The hash of the
// DER encoded public key: the value (excluding tag and length) of the
// subject public key field in the issuer's certificate."
func (c CertificateHashDataType) IssuerKeyHash() CiString128Type {
	return c.issuerKeyHash
}

// SerialNumber returns serialNumber (section 6.1). Spec: "The serial
// number as a hexadecimal string without leading zeroes (and without the
// prefix 0x)."
func (c CertificateHashDataType) SerialNumber() CiString40Type {
	return c.serialNumber
}

// String returns a text form of the [CertificateHashDataType] for
// debugging, with each field under its spec field name, in spec order. For
// example:
//
//	CertificateHashDataType{hashAlgorithm: SHA256, issuerNameHash: 6A0B,
//	issuerKeyHash: 0F1E, serialNumber: FFF}
//
// (shown here on two lines; String returns one line).
//
// The format may change between releases; do not parse it.
func (c CertificateHashDataType) String() string {
	return "CertificateHashDataType{hashAlgorithm: " +
		c.hashAlgorithm.String() +
		", issuerNameHash: " + c.issuerNameHash.String() +
		", issuerKeyHash: " + c.issuerKeyHash.String() +
		", serialNumber: " + c.serialNumber.String() + "}"
}
