//go:build !functional && !integration

package ocpp16types_test

import (
	"fmt"

	st "github.com/evcorehq/ocpp16types"
)

// ExampleNewCertificateHashDataType builds the CertificateHashDataType of a
// DeleteCertificate.req (Security Whitepaper section 6.1). Each field is
// built with its own constructor first.
func ExampleNewCertificateHashDataType() {
	nameHash, err := st.NewCiString128Type("6A0B1C2D")
	if err != nil {
		fmt.Println(err)

		return
	}

	keyHash, err := st.NewCiString128Type("0F1E2D3C")
	if err != nil {
		fmt.Println(err)

		return
	}

	serial, err := st.NewCiString40Type("FFF")
	if err != nil {
		fmt.Println(err)

		return
	}

	data, err := st.NewCertificateHashDataType(st.CertificateHashDataTypeFields{
		HashAlgorithm:  st.HashAlgorithmEnumTypeSHA256,
		IssuerNameHash: nameHash,
		IssuerKeyHash:  keyHash,
		SerialNumber:   serial,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(data.SerialNumber())
	// Output:
	// FFF
}

// ExampleNewCertificateHashDataType_leadingZero shows the error for a
// serial number with a leading zero: "The string shall not have any
// leading zeroes." (section 6.1).
func ExampleNewCertificateHashDataType_leadingZero() {
	serial, _ := st.NewCiString40Type("0FFF")

	_, err := st.NewCertificateHashDataType(st.CertificateHashDataTypeFields{
		HashAlgorithm:  st.HashAlgorithmEnumTypeSHA256,
		IssuerNameHash: st.CiString128Type{},
		IssuerKeyHash:  st.CiString128Type{},
		SerialNumber:   serial,
	})

	fmt.Println(err)
	// Output:
	// serialNumber: invalid value (4 bytes): the string shall not have any leading zeroes (CiString40Type, OCPP 1.6 Security section 6.1)
}

// ExampleNewFirmwareType builds the firmware of a SignedUpdateFirmware.req
// (Security Whitepaper section 6.9).
func ExampleNewFirmwareType() {
	retrieve, err := st.NewDateTime("2025-01-02T15:00:00Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	firmware, err := st.NewFirmwareType(st.FirmwareTypeFields{
		Location:           "https://example.com/firmware.bin",
		RetrieveDateTime:   retrieve,
		InstallDateTime:    nil,
		SigningCertificate: "-----BEGIN CERTIFICATE-----",
		Signature:          "c2lnbmF0dXJl",
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(firmware)
	// Output:
	// FirmwareType{location: https://example.com/firmware.bin, retrieveDateTime: 2025-01-02T15:00:00Z, signingCertificate: 27 chars, signature: 12 chars}
}

// ExampleNewLogParametersType builds the log parameters of a GetLog.req
// (Security Whitepaper section 6.14).
func ExampleNewLogParametersType() {
	oldest, err := st.NewDateTime("2025-01-01T00:00:00Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	params, err := st.NewLogParametersType(st.LogParametersTypeFields{
		RemoteLocation:  "ftp://example.com/logs",
		OldestTimestamp: &oldest,
		LatestTimestamp: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(params)
	// Output:
	// LogParametersType{remoteLocation: ftp://example.com/logs, oldestTimestamp: 2025-01-01T00:00:00Z}
}
