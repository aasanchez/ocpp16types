package ocpp16types_test

// The examples in this file mirror the code blocks in README.md.
// If you change one, change the other, so the README always compiles.

import (
	"errors"
	"fmt"

	types "github.com/aasanchez/ocpp16types"
)

// Example_readmeCiString mirrors the README section "Creating a CiString".
func Example_readmeCiString() {
	cistr, err := types.NewCiString20Type("ABC123")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(cistr.Value())
	// Output:
	// ABC123
}

// Example_readmeEnumeration mirrors the README section
// "Working with Enumerations".
func Example_readmeEnumeration() {
	status := types.AuthorizationStatusAccepted
	fmt.Println(status.IsValid())
	fmt.Println(status.String())
	// Output:
	// true
	// Accepted
}

// Example_readmeIDTagInfo mirrors the README section
// "Building an IDTagInfo with Optional Fields".
func Example_readmeIDTagInfo() {
	dt, err := types.NewDateTime("2026-12-31T23:59:59Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	parentStr, err := types.NewCiString20Type("ParentTag001")
	if err != nil {
		fmt.Println(err)

		return
	}

	info, err := types.NewIDTagInfo(types.AuthorizationStatusAccepted)
	if err != nil {
		fmt.Println(err)

		return
	}

	info = info.
		WithExpiryDate(dt).
		WithParentIDTag(types.NewIDToken(parentStr))

	fmt.Println(info)
	// Output:
	// IDTagInfo{Status: Accepted, ExpiryDate: 2026-12-31T23:59:59Z, ParentIDTag: ParentTag001}
}

// Example_readmeErrors mirrors the README section
// "Error Handling with Sentinel Errors".
func Example_readmeErrors() {
	_, err := types.NewCiString20Type("")
	if errors.Is(err, types.ErrEmptyValue) {
		fmt.Println("empty input")
	}

	_, err = types.NewInteger(2147483648)
	if errors.Is(err, types.ErrInvalidValue) {
		fmt.Println("out-of-range value")
	}
	// Output:
	// empty input
	// out-of-range value
}

// authorizeReqInput is the raw input for an Authorize.req message.
type authorizeReqInput struct {
	IDTag string
}

// authorizeReqMessage represents an OCPP 1.6 Authorize.req message.
type authorizeReqMessage struct {
	IDTag types.IDToken
}

// authorizeReq builds a validated Authorize.req message.
func authorizeReq(input authorizeReqInput) (authorizeReqMessage, error) {
	str, err := types.NewCiString20Type(input.IDTag)
	if err != nil {
		return authorizeReqMessage{}, fmt.Errorf("idTag: %w", err)
	}

	return authorizeReqMessage{IDTag: types.NewIDToken(str)}, nil
}

// Example_readmeAuthorizeReq mirrors the README section
// "Example: Authorize.req".
func Example_readmeAuthorizeReq() {
	msg, err := authorizeReq(authorizeReqInput{IDTag: "RFID-TAG-123"})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(msg.IDTag)

	_, err = authorizeReq(authorizeReqInput{IDTag: ""})
	fmt.Println(errors.Is(err, types.ErrEmptyValue))
	// Output:
	// RFID-TAG-123
	// true
}

// authorizeConfInput is the raw input for an Authorize.conf message.
type authorizeConfInput struct {
	Status      string
	ExpiryDate  *string // optional
	ParentIDTag *string // optional
}

// authorizeConfMessage represents an OCPP 1.6 Authorize.conf message.
type authorizeConfMessage struct {
	IDTagInfo types.IDTagInfo
}

// authorizeConf builds a validated Authorize.conf message.
func authorizeConf(input authorizeConfInput) (authorizeConfMessage, error) {
	// Validate status (required)
	info, err := types.NewIDTagInfo(
		types.AuthorizationStatus(input.Status),
	)
	if err != nil {
		return authorizeConfMessage{}, fmt.Errorf("status: %w", err)
	}

	// Apply optional fields
	if input.ExpiryDate != nil {
		expiryDate, err := types.NewDateTime(*input.ExpiryDate)
		if err != nil {
			return authorizeConfMessage{}, fmt.Errorf("expiryDate: %w", err)
		}

		info = info.WithExpiryDate(expiryDate)
	}

	if input.ParentIDTag != nil {
		ciStr, err := types.NewCiString20Type(*input.ParentIDTag)
		if err != nil {
			return authorizeConfMessage{}, fmt.Errorf("parentIdTag: %w", err)
		}

		info = info.WithParentIDTag(types.NewIDToken(ciStr))
	}

	return authorizeConfMessage{IDTagInfo: info}, nil
}

// Example_readmeAuthorizeConf mirrors the README section
// "Example: Authorize.conf".
func Example_readmeAuthorizeConf() {
	expiry := "2026-12-31T23:59:59Z"
	parent := "ParentTag001"

	msg, err := authorizeConf(authorizeConfInput{
		Status:      "Accepted",
		ExpiryDate:  &expiry,
		ParentIDTag: &parent,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(msg.IDTagInfo)
	// Output:
	// IDTagInfo{Status: Accepted, ExpiryDate: 2026-12-31T23:59:59Z, ParentIDTag: ParentTag001}
}

// bootNotificationReqMessage mirrors the README section
// "Example: BootNotification.req struct".
type bootNotificationReqMessage struct {
	ChargePointVendor       types.CiString20Type
	ChargePointModel        types.CiString20Type
	ChargePointSerialNumber *types.CiString25Type // optional
	ChargeBoxSerialNumber   *types.CiString25Type // optional
	FirmwareVersion         *types.CiString50Type // optional
	Iccid                   *types.CiString20Type // optional
	Imsi                    *types.CiString20Type // optional
	MeterType               *types.CiString25Type // optional
	MeterSerialNumber       *types.CiString25Type // optional
}

// Example_readmeBootNotificationReq shows that the README struct compiles.
func Example_readmeBootNotificationReq() {
	vendor, err := types.NewCiString20Type("VendorX")
	if err != nil {
		fmt.Println(err)

		return
	}

	model, err := types.NewCiString20Type("ModelY")
	if err != nil {
		fmt.Println(err)

		return
	}

	msg := bootNotificationReqMessage{
		ChargePointVendor: vendor,
		ChargePointModel:  model,
	}

	fmt.Println(msg.ChargePointVendor, msg.ChargePointModel, msg.FirmwareVersion == nil)
	// Output:
	// VendorX ModelY true
}
