//go:build !functional && !integration

package ocpp16types_test

import (
	"strings"
	"testing"

	st "github.com/evcorehq/ocpp16types"
)

// Lengths of the longest valid values of the Security Whitepaper classes
// (sections 6.1 and 6.9).
const (
	// benchSHA512Digits is the length of a SHA-512 hash in hexbinary
	// format.
	benchSHA512Digits = 128
	// benchSerialDigits is the length of a 20-byte serial number in
	// hexadecimal.
	benchSerialDigits = 40
	// benchCertificateChars is the maximum length of signingCertificate.
	benchCertificateChars = 5500
	// benchSignatureChars is the maximum length of signature.
	benchSignatureChars = 800
)

// BenchmarkNewCertificateHashDataType_SHA512 checks the longest hashes and
// serial number, which the hex format rules scan character by character.
func BenchmarkNewCertificateHashDataType_SHA512(b *testing.B) {
	b.ReportAllocs()

	hash, err := st.NewCiString128Type(strings.Repeat("A", benchSHA512Digits))
	if err != nil {
		b.Fatal(err)
	}

	serial, err := st.NewCiString40Type(strings.Repeat("F", benchSerialDigits))
	if err != nil {
		b.Fatal(err)
	}

	fields := st.CertificateHashDataTypeFields{
		HashAlgorithm:  st.HashAlgorithmEnumTypeSHA512,
		IssuerNameHash: hash,
		IssuerKeyHash:  hash,
		SerialNumber:   serial,
	}

	for b.Loop() {
		_, err := st.NewCertificateHashDataType(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkNewFirmwareType_MaxLength checks the longest certificate and
// signature, whose lengths are counted in characters.
func BenchmarkNewFirmwareType_MaxLength(b *testing.B) {
	b.ReportAllocs()

	fields := st.FirmwareTypeFields{
		Location:           "https://example.com/firmware.bin",
		RetrieveDateTime:   mustDateTime(b),
		InstallDateTime:    nil,
		SigningCertificate: strings.Repeat("A", benchCertificateChars),
		Signature:          strings.Repeat("B", benchSignatureChars),
	}

	for b.Loop() {
		_, err := st.NewFirmwareType(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewLogParametersType(b *testing.B) {
	b.ReportAllocs()

	oldest := mustDateTime(b)

	fields := st.LogParametersTypeFields{
		RemoteLocation:  "ftp://example.com/logs",
		OldestTimestamp: &oldest,
		LatestTimestamp: nil,
	}

	for b.Loop() {
		_, err := st.NewLogParametersType(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}
