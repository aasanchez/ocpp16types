//go:build !functional && !integration

package ocpp16types_test

import (
	"strings"
	"testing"

	st "github.com/evcorehq/ocpp16types"
)

const (
	// hexDigits are the characters of a hash or a serial number in
	// hexbinary format (Security Whitepaper section 6.1).
	hexDigits = "0123456789abcdefABCDEF"
	// hexDigitsPerByte is the number of digits of one byte in hexbinary
	// format.
	hexDigitsPerByte = 2
	// singleDigit is the length of the serial number "0", the only one
	// that can start with 0.
	singleDigit = 1
	// evenRemainder is the remainder of an even number of digits.
	evenRemainder = 0
	// The maximum lengths of the string fields (sections 6.9 and 6.14).
	maxLocation    = 512
	maxCertificate = 5500
	maxSignature   = 800
	// pemLineBreaks are the characters that PEM text adds to printable
	// ASCII.
	pemLineBreaks = "\r\n"
)

// FuzzCertificateHashDataType checks that NewCertificateHashDataType
// accepts the fields if and only if the hashes are in hexbinary format and
// the serial number is hexadecimal without leading zeroes (section 6.1),
// and that it keeps the fields it accepts.
func FuzzCertificateHashDataType(f *testing.F) {
	f.Add("SHA256", "6A0B", "0F1E", "FFF")
	f.Add("SHA512", "", "", "0")
	f.Add("MD5", "ABC", "XY", "0x0F")

	f.Fuzz(func(t *testing.T, algorithm, nameHash, keyHash, serial string) {
		skipLarge(t, nameHash+keyHash+serial)

		nameValue, nameErr := st.NewCiString128Type(nameHash)
		keyValue, keyErr := st.NewCiString128Type(keyHash)
		serialValue, serialErr := st.NewCiString40Type(serial)

		if nameErr != nil || keyErr != nil || serialErr != nil {
			t.Skip("a field is not a CiString of its type")
		}

		checkCertificateHashData(t, st.CertificateHashDataTypeFields{
			HashAlgorithm:  st.HashAlgorithmEnumType(algorithm),
			IssuerNameHash: nameValue,
			IssuerKeyHash:  keyValue,
			SerialNumber:   serialValue,
		})
	})
}

// checkCertificateHashData checks NewCertificateHashDataType on fields.
func checkCertificateHashData(
	t *testing.T,
	fields st.CertificateHashDataTypeFields,
) {
	t.Helper()

	data, err := st.NewCertificateHashDataType(fields)

	valid := fields.HashAlgorithm.IsValid() &&
		isHexBinary(fields.IssuerNameHash.Value()) &&
		isHexBinary(fields.IssuerKeyHash.Value()) &&
		isSerialNumber(fields.SerialNumber.Value())

	if !valid {
		checkRejectedClass(t, data, st.CertificateHashDataType{}, err)

		return
	}

	if err != nil {
		t.Fatalf(unexpectedErrorFormat, err)
	}

	if data.SerialNumber() != fields.SerialNumber ||
		data.IssuerNameHash() != fields.IssuerNameHash ||
		data.IssuerKeyHash() != fields.IssuerKeyHash {
		t.Fatalf("NewCertificateHashDataType() = %v", data)
	}
}

// isHexBinary reports whether text has only hexadecimal digits, two for
// each byte.
func isHexBinary(text string) bool {
	return isHexText(text) && len(text)%hexDigitsPerByte == evenRemainder
}

// isSerialNumber reports whether text is hexadecimal without leading
// zeroes.
func isSerialNumber(text string) bool {
	return isHexText(text) &&
		(len(text) <= singleDigit || !strings.HasPrefix(text, "0"))
}

// isHexText reports whether every character of text is in hexDigits.
func isHexText(text string) bool {
	return strings.Trim(text, hexDigits) == ""
}

// FuzzFirmwareType checks that NewFirmwareType accepts the string fields
// if and only if each one is within the maximum length of its field type
// (section 6.9), counted in characters, and is printable ASCII (OCPP 1.6
// section 2.2). signingCertificate, PEM text, may also hold CR and LF.
func FuzzFirmwareType(f *testing.F) {
	f.Add("https://example.com/fw.bin", "-----BEGIN CERTIFICATE-----", "c2ln")
	f.Add("", "", "")
	f.Add("https://example.com/é", "-----BEGIN-----\r\nMIIB\n", "c2ln\n")

	f.Fuzz(func(t *testing.T, location, certificate, signature string) {
		checkFirmware(t, st.FirmwareTypeFields{
			Location:           location,
			RetrieveDateTime:   st.DateTime{},
			InstallDateTime:    nil,
			SigningCertificate: certificate,
			Signature:          signature,
		})
	})
}

// checkFirmware checks NewFirmwareType on fields.
func checkFirmware(t *testing.T, fields st.FirmwareTypeFields) {
	t.Helper()

	firmware, err := st.NewFirmwareType(fields)

	valid := isText(fields.Location, maxLocation, "") &&
		isText(fields.SigningCertificate, maxCertificate, pemLineBreaks) &&
		isText(fields.Signature, maxSignature, "")

	if !valid {
		checkRejectedClass(t, firmware, st.FirmwareType{}, err)

		return
	}

	if err != nil {
		t.Fatalf(unexpectedErrorFormat, err)
	}

	if firmware.Location() != fields.Location ||
		firmware.SigningCertificate() != fields.SigningCertificate ||
		firmware.Signature() != fields.Signature {
		t.Fatalf("NewFirmwareType() = %v", firmware)
	}
}

// FuzzLogParametersType checks that NewLogParametersType accepts
// remoteLocation if and only if it has at most 512 characters (section
// 6.14) and is printable ASCII (OCPP 1.6 section 2.2).
func FuzzLogParametersType(f *testing.F) {
	f.Add("ftp://example.com/logs")
	f.Add("")
	f.Add("ftp://example.com/\x00")

	f.Fuzz(func(t *testing.T, location string) {
		params, err := st.NewLogParametersType(st.LogParametersTypeFields{
			RemoteLocation:  location,
			OldestTimestamp: nil,
			LatestTimestamp: nil,
		})

		if !isText(location, maxLocation, "") {
			checkRejectedClass(t, params, st.LogParametersType{}, err)

			return
		}

		if err != nil || params.RemoteLocation() != location {
			t.Fatalf("NewLogParametersType() = %v, %v", params, err)
		}
	})
}

// isText reports whether text has at most maxLen characters and each
// character is printable ASCII (32 to 126) or one of extra.
func isText(text string, maxLen int, extra string) bool {
	if len([]rune(text)) > maxLen {
		return false
	}

	for _, char := range text {
		printable := char >= ' ' && char <= '~'
		if !printable && !strings.ContainsRune(extra, char) {
			return false
		}
	}

	return true
}
