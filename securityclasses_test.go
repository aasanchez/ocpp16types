//go:build !functional && !integration

package ocpp16types

import (
	"strings"
	"testing"
)

const (
	// wantThreeErrorsFmt is the failure text of a test that wants three
	// errors.
	wantThreeErrorsFmt = "got %d errors, want 3: %v"
	// testSHA256Hash is a SHA-256 hash in hexbinary format.
	testSHA256Hash = "6A0B1C2D3E4F5A6B7C8D9E0F1A2B3C4D" +
		"5E6F7A8B9C0D1E2F3A4B5C6D7E8F9A0B"
	// testSerial is the serial number 4095 (section 6.1).
	testSerial = "FFF"
	// testFirmwareURL is a firmware location.
	testFirmwareURL = "https://example.com/firmware.bin"
	// testLogURL is a log location.
	testLogURL = "ftp://example.com/logs"
	// sectionCertificateHashData is the Section of the rules of
	// CertificateHashDataType.
	sectionCertificateHashData = "Security 6.1"
	// typeCiString128 and typeCiString40 are the types of the hash fields.
	typeCiString128 = "CiString128Type"
	typeCiString40  = "CiString40Type"
	// typeHashAlgorithm is the type of hashAlgorithm.
	typeHashAlgorithm = "HashAlgorithmEnumType"
	// fieldLocation is the spec name of the location field.
	fieldLocation = "location"
	// ruleString512 is the field type of location and remoteLocation.
	ruleString512 = "string[0..512]"
	// methodString names the String method in a test failure.
	methodString = "String"
	// threeItems is the length of a list of three errors.
	threeItems = 3
)

// hashFields returns valid CertificateHashDataTypeFields with serial as
// serialNumber and hash as both hashes.
func hashFields(
	t *testing.T,
	hash, serial string,
) CertificateHashDataTypeFields {
	t.Helper()

	hashValue, err := NewCiString128Type(hash)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	serialValue, err := NewCiString40Type(serial)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	return CertificateHashDataTypeFields{
		HashAlgorithm:  HashAlgorithmEnumTypeSHA256,
		IssuerNameHash: hashValue,
		IssuerKeyHash:  hashValue,
		SerialNumber:   serialValue,
	}
}

func TestNewCertificateHashDataType_Valid(t *testing.T) {
	t.Parallel()

	for _, serial := range []string{testSerial, "0", "1a2B", emptyString} {
		data, err := NewCertificateHashDataType(
			hashFields(t, strings.ToLower(testSHA256Hash), serial),
		)
		if err != nil {
			t.Fatalf("serial %q: "+errUnexpectedFmt, serial, err)
		}

		wantString(t, "SerialNumber", data.SerialNumber().Value(), serial)
	}
}

func TestCertificateHashDataType_Accessors(t *testing.T) {
	t.Parallel()

	data, err := NewCertificateHashDataType(
		hashFields(t, testSHA256Hash, testSerial),
	)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	wantString(t, "HashAlgorithm", data.HashAlgorithm().String(), "SHA256")
	wantString(t, "IssuerNameHash", data.IssuerNameHash().Value(),
		testSHA256Hash)
	wantString(t, "IssuerKeyHash", data.IssuerKeyHash().Value(),
		testSHA256Hash)
	wantString(t, methodString, data.String(),
		"CertificateHashDataType{hashAlgorithm: SHA256, issuerNameHash: "+
			testSHA256Hash+", issuerKeyHash: "+testSHA256Hash+
			", serialNumber: FFF}")
}

func TestNewCertificateHashDataType_EmptyAlgorithm(t *testing.T) {
	t.Parallel()

	fields := hashFields(t, testSHA256Hash, testSerial)
	fields.HashAlgorithm = ""

	_, err := NewCertificateHashDataType(fields)
	requireValidationError(t, err, ValidationError{
		Field:   "hashAlgorithm",
		Type:    typeHashAlgorithm,
		Value:   "",
		Rule:    hashAlgorithmRule,
		Section: sectionCertificateHashData,
		Err:     ErrEmptyValue,
	})
}

func TestNewCertificateHashDataType_UnknownAlgorithm(t *testing.T) {
	t.Parallel()

	fields := hashFields(t, testSHA256Hash, testSerial)
	fields.HashAlgorithm = "MD5"

	_, err := NewCertificateHashDataType(fields)
	requireValidationError(t, err, ValidationError{
		Field:   "hashAlgorithm",
		Type:    typeHashAlgorithm,
		Value:   "MD5",
		Rule:    enumRule(typeHashAlgorithm),
		Section: "Security 6.12",
		Err:     ErrInvalidValue,
	})
}

func TestNewCertificateHashDataType_HashNotHexBinary(t *testing.T) {
	t.Parallel()

	// "ABC" has an odd number of digits, "XY" is not hexadecimal.
	for _, hash := range []string{"ABC", "XY"} {
		fields := hashFields(t, testSHA256Hash, testSerial)
		fields.IssuerKeyHash, _ = NewCiString128Type(hash)

		_, err := NewCertificateHashDataType(fields)
		requireValidationError(t, err, ValidationError{
			Field:   "issuerKeyHash",
			Type:    typeCiString128,
			Value:   hash,
			Rule:    hexBinaryRule,
			Section: sectionCertificateHashData,
			Err:     ErrInvalidValue,
		})
	}
}

func TestNewCertificateHashDataType_SerialLeadingZero(t *testing.T) {
	t.Parallel()

	_, err := NewCertificateHashDataType(
		hashFields(t, testSHA256Hash, "0FFF"),
	)
	requireValidationError(t, err, ValidationError{
		Field:   "serialNumber",
		Type:    typeCiString40,
		Value:   "0FFF",
		Rule:    serialNumberZeroesRule,
		Section: sectionCertificateHashData,
		Err:     ErrInvalidValue,
	})
}

// TestNewCertificateHashDataType_SerialPrefix checks that "0x0FFF" breaks
// both serialNumber rules, and that a wrong name hash is reported too: the
// constructor reports every failing rule.
func TestNewCertificateHashDataType_SerialPrefix(t *testing.T) {
	t.Parallel()

	fields := hashFields(t, testSHA256Hash, "0xFFF")
	fields.IssuerNameHash, _ = NewCiString128Type("G0")

	_, err := NewCertificateHashDataType(fields)

	found := ValidationErrors(err)
	if len(found) != threeItems {
		t.Fatalf(wantThreeErrorsFmt, len(found), err)
	}

	for i, rule := range []string{
		hexBinaryRule, serialNumberHexRule, serialNumberZeroesRule,
	} {
		if found[i].Rule != rule {
			t.Errorf("error %d: Rule = %q, want %q", i, found[i].Rule, rule)
		}
	}
}

func TestNewFirmwareType_Valid(t *testing.T) {
	t.Parallel()

	install := mustDateTime(t, testTimestamp2025)

	firmware, err := NewFirmwareType(FirmwareTypeFields{
		Location:         testFirmwareURL,
		RetrieveDateTime: mustDateTime(t, testTimestamp2025),
		InstallDateTime:  &install,
		SigningCertificate: strings.Repeat(
			repeatCharA, firmwareSigningCertificateMax,
		),
		Signature: strings.Repeat(repeatCharB, firmwareSignatureMax),
	})
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	wantString(t, "Location", firmware.Location(), testFirmwareURL)
	wantString(t, "RetrieveDateTime", firmware.RetrieveDateTime().String(),
		testTimestamp2025)
	wantString(t, "InstallDateTime", firmware.InstallDateTime().String(),
		testTimestamp2025)
	wantString(t, "SigningCertificate length",
		charCount(firmware.SigningCertificate()), "5500 chars")
	wantString(t, "Signature length", charCount(firmware.Signature()),
		"800 chars")
	wantString(t, methodString, firmware.String(),
		"FirmwareType{location: "+testFirmwareURL+", retrieveDateTime: "+
			testTimestamp2025+", installDateTime: "+testTimestamp2025+
			", signingCertificate: 5500 chars, signature: 800 chars}")
}

func TestNewFirmwareType_NoOptionalFields(t *testing.T) {
	t.Parallel()

	firmware, err := NewFirmwareType(FirmwareTypeFields{
		Location:           "",
		RetrieveDateTime:   mustDateTime(t, testTimestamp2025),
		InstallDateTime:    nil,
		SigningCertificate: "",
		Signature:          "x",
	})
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if firmware.InstallDateTime() != nil {
		t.Errorf("InstallDateTime() = %v, want nil", firmware.InstallDateTime())
	}

	wantString(t, methodString, firmware.String(),
		"FirmwareType{location: , retrieveDateTime: "+testTimestamp2025+
			", signingCertificate: 0 chars, signature: 1 char}")
}

// TestNewFirmwareType_TooLong checks that each string field one character
// over its maximum gets its own error, counted in characters.
func TestNewFirmwareType_TooLong(t *testing.T) {
	t.Parallel()

	_, err := NewFirmwareType(FirmwareTypeFields{
		Location: strings.Repeat(
			repeatCharA, firmwareLocationMax+oneItem,
		),
		RetrieveDateTime: mustDateTime(t, testTimestamp2025),
		InstallDateTime:  nil,
		SigningCertificate: strings.Repeat(
			repeatCharA, firmwareSigningCertificateMax+oneItem,
		),
		Signature: strings.Repeat(
			repeatCharB, firmwareSignatureMax+oneItem,
		),
	})

	found := ValidationErrors(err)
	if len(found) != threeItems {
		t.Fatalf(wantThreeErrorsFmt, len(found), err)
	}

	for index, want := range []struct{ field, rule string }{
		{fieldLocation, ruleString512},
		{"signingCertificate", "string[0..5500]"},
		{"signature", "string[0..800]"},
	} {
		got := found[index]
		if got.Field != want.field || got.Rule != want.rule ||
			got.Type != stringType || got.Section != "Security 6.9" {
			t.Errorf("error %d = %+v, want field %q, rule %q", index, *got,
				want.field, want.rule)
		}
	}
}

// TestNewFirmwareType_PrintableASCII checks the rule of OCPP 1.6 section
// 2.2 on each field. signingCertificate is PEM text, so it also accepts the
// line breaks CR and LF.
func TestNewFirmwareType_PrintableASCII(t *testing.T) {
	t.Parallel()

	_, err := NewFirmwareType(FirmwareTypeFields{
		Location:           "https://example.com/é",
		RetrieveDateTime:   mustDateTime(t, testTimestamp2025),
		InstallDateTime:    nil,
		SigningCertificate: "-----BEGIN CERTIFICATE-----\tMIIB",
		Signature:          "c2ln\n",
	})

	found := ValidationErrors(err)
	if len(found) != threeItems {
		t.Fatalf(wantThreeErrorsFmt, len(found), err)
	}

	for index, field := range []string{
		fieldLocation, "signingCertificate", "signature",
	} {
		got := found[index]
		if got.Field != field || got.Rule != printableASCIIRule ||
			got.Section != printableASCIISection {
			t.Errorf("error %d = %+v, want field %q", index, *got, field)
		}
	}
}

func TestNewFirmwareType_PEMLineBreaks(t *testing.T) {
	t.Parallel()

	_, err := NewFirmwareType(FirmwareTypeFields{
		Location:         testFirmwareURL,
		RetrieveDateTime: mustDateTime(t, testTimestamp2025),
		InstallDateTime:  nil,
		SigningCertificate: "-----BEGIN CERTIFICATE-----\r\nMIIB\n" +
			"-----END CERTIFICATE-----\n",
		Signature: "c2lnbmF0dXJl",
	})
	if err != nil {
		t.Errorf("PEM text with line breaks: "+errUnexpectedFmt, err)
	}
}

// TestNewFirmwareType_LengthAndCharacters checks that a field that breaks
// both rules gets both errors.
func TestNewFirmwareType_LengthAndCharacters(t *testing.T) {
	t.Parallel()

	_, err := NewFirmwareType(FirmwareTypeFields{
		Location:           strings.Repeat("é", firmwareLocationMax+oneItem),
		RetrieveDateTime:   mustDateTime(t, testTimestamp2025),
		InstallDateTime:    nil,
		SigningCertificate: "",
		Signature:          "",
	})

	found := ValidationErrors(err)
	if len(found) != twoItems || found[firstIndex].Rule != ruleString512 ||
		found[secondIndex].Rule != printableASCIIRule {
		t.Fatalf("got %v, want the length and printable ASCII errors", err)
	}
}

func TestNewLogParametersType_Valid(t *testing.T) {
	t.Parallel()

	oldest := mustDateTime(t, "2025-01-01T00:00:00Z")
	latest := mustDateTime(t, testTimestamp2025)

	params, err := NewLogParametersType(LogParametersTypeFields{
		RemoteLocation:  testLogURL,
		OldestTimestamp: &oldest,
		LatestTimestamp: &latest,
	})
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	wantString(t, "RemoteLocation", params.RemoteLocation(), testLogURL)
	wantString(t, "OldestTimestamp", params.OldestTimestamp().String(),
		"2025-01-01T00:00:00Z")
	wantString(t, "LatestTimestamp", params.LatestTimestamp().String(),
		testTimestamp2025)
	wantString(t, methodString, params.String(),
		"LogParametersType{remoteLocation: "+testLogURL+
			", oldestTimestamp: 2025-01-01T00:00:00Z, latestTimestamp: "+
			testTimestamp2025+"}")
}

func TestNewLogParametersType_NoOptionalFields(t *testing.T) {
	t.Parallel()

	params, err := NewLogParametersType(LogParametersTypeFields{
		RemoteLocation:  testLogURL,
		OldestTimestamp: nil,
		LatestTimestamp: nil,
	})
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if params.OldestTimestamp() != nil || params.LatestTimestamp() != nil {
		t.Error("timestamps should be nil")
	}

	wantString(t, methodString, params.String(),
		"LogParametersType{remoteLocation: "+testLogURL+"}")
}

func TestNewLogParametersType_TooLong(t *testing.T) {
	t.Parallel()

	location := strings.Repeat(repeatCharA, logRemoteLocationMax+oneItem)

	_, err := NewLogParametersType(LogParametersTypeFields{
		RemoteLocation:  location,
		OldestTimestamp: nil,
		LatestTimestamp: nil,
	})
	requireValidationError(t, err, ValidationError{
		Field:   "remoteLocation",
		Type:    stringType,
		Value:   location,
		Rule:    ruleString512,
		Section: "Security 6.14",
		Err:     ErrInvalidValue,
	})
}

func TestNewLogParametersType_PrintableASCII(t *testing.T) {
	t.Parallel()

	location := "ftp://example.com/\x00logs"

	_, err := NewLogParametersType(LogParametersTypeFields{
		RemoteLocation:  location,
		OldestTimestamp: nil,
		LatestTimestamp: nil,
	})
	requireValidationError(t, err, ValidationError{
		Field:   "remoteLocation",
		Type:    stringType,
		Value:   location,
		Rule:    printableASCIIRule,
		Section: printableASCIISection,
		Err:     ErrInvalidValue,
	})
}

// TestSecurityClasses_CopyOnRead checks that a change to a pointer that an
// accessor returns does not change the class value.
func TestSecurityClasses_CopyOnRead(t *testing.T) {
	t.Parallel()

	install := mustDateTime(t, testTimestamp2025)

	firmware, err := NewFirmwareType(FirmwareTypeFields{
		Location:           testFirmwareURL,
		RetrieveDateTime:   install,
		InstallDateTime:    &install,
		SigningCertificate: "",
		Signature:          "",
	})
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	install = mustDateTime(t, "2030-01-01T00:00:00Z")
	*firmware.InstallDateTime() = install

	wantString(t, "InstallDateTime", firmware.InstallDateTime().String(),
		testTimestamp2025)
}
