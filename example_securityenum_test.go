//go:build !functional && !integration

package ocpp16types_test

import (
	"errors"
	"fmt"

	st "github.com/evcorehq/ocpp16types"
)

// ExampleParseHashAlgorithmEnumType parses the hashAlgorithm of a
// CertificateHashDataType (Security Whitepaper section 6.12). The match is
// exact, so "sha256" is not a value, and the error cites the whitepaper
// section.
func ExampleParseHashAlgorithmEnumType() {
	algorithm, err := st.ParseHashAlgorithmEnumType("SHA256")
	fmt.Println(algorithm, err)

	_, err = st.ParseHashAlgorithmEnumType("sha256")
	fmt.Println(errors.Is(err, st.ErrInvalidValue))
	fmt.Println(err)
	// Output:
	// SHA256 <nil>
	// true
	// invalid value (6 bytes): not a value of the HashAlgorithmEnumType enumeration (HashAlgorithmEnumType, OCPP 1.6 Security section 6.12)
}

// ExampleFirmwareStatusEnumType shows that the whitepaper enumeration and
// the OCPP 1.6 enumeration FirmwareStatus are different types with
// different values: "SignatureVerified" exists only in the whitepaper.
func ExampleFirmwareStatusEnumType() {
	fmt.Println(st.FirmwareStatusEnumTypeSignatureVerified.IsValid())
	fmt.Println(st.FirmwareStatus("SignatureVerified").IsValid())
	// Output:
	// true
	// false
}
