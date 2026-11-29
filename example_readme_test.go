package ocpp16types_test

// The examples in this file mirror the code blocks in README.md, and show
// on pkg.go.dev as package examples named by task. If you change one,
// change the other, so the README always compiles.

import (
	"errors"
	"fmt"
	"math"

	types "github.com/aasanchez/ocpp16types"
)

// Example_createCiString mirrors the README section "Creating a CiString".
func Example_createCiString() {
	cistr, err := types.NewCiString20Type("ABC123")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(cistr.Value())

	// The length is a maximum, not a required length (errata 3.58 to 3.62),
	// so an empty CiString is valid.
	empty, err := types.NewCiString20Type("")
	fmt.Println(len(empty.Value()), err)
	// Output:
	// ABC123
	// 0 <nil>
}

// Example_compareCiStrings mirrors the README section
// "Comparing CiStrings".
func Example_compareCiStrings() {
	upper, err := types.NewCiString20Type("RFID-ABC123")
	if err != nil {
		fmt.Println(err)

		return
	}

	lower, err := types.NewCiString20Type("rfid-abc123")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(upper.Equal(lower))
	fmt.Println(upper == lower)
	fmt.Println(lower.Value())

	// IdToken (7.28) "is a case insensitive string" too.
	fmt.Println(types.NewIdToken(upper).Equal(types.NewIdToken(lower)))
	// Output:
	// true
	// false
	// rfid-abc123
	// true
}

// Example_parseEnumeration mirrors the README section
// "Working with Enumerations".
func Example_parseEnumeration() {
	status := types.AuthorizationStatusAccepted
	fmt.Println(status.IsValid())
	fmt.Println(status.String())

	// Parse a value received from the other party. Only the exact spec
	// spelling (section 7.2) is accepted.
	parsed, err := types.ParseAuthorizationStatus("Accepted")
	fmt.Println(parsed == types.AuthorizationStatusAccepted, err)

	_, err = types.ParseAuthorizationStatus("accepted")
	fmt.Println(errors.Is(err, types.ErrInvalidValue))
	// Output:
	// true
	// Accepted
	// true <nil>
	// true
}

// Example_buildIdTagInfo mirrors the README section
// "Building an IdTagInfo with Optional Fields".
func Example_buildIdTagInfo() {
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

	parent := types.NewIdToken(parentStr)

	info, err := types.NewIdTagInfo(types.IdTagInfoFields{
		ExpiryDate:  &dt,
		ParentIdTag: &parent,
		Status:      types.AuthorizationStatusAccepted,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(info)
	// Output:
	// IdTagInfo{expiryDate: 2026-12-31T23:59:59Z, parentIdTag: ParentTag001, status: Accepted}
}

// Example_readOptionalField mirrors the README section
// "Reading Optional Fields".
func Example_readOptionalField() {
	info, err := types.NewIdTagInfo(types.IdTagInfoFields{
		Status: types.AuthorizationStatusAccepted,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	if expiry := info.ExpiryDate(); expiry != nil {
		fmt.Println("expires at", expiry.String())
	} else {
		// Section 7.27: "If expiryDate is not given, the status has no end
		// date."
		fmt.Println("no end date")
	}
	// Output:
	// no end date
}

// Example_chargingRateFraction mirrors the README section
// "Charging Rates with One Fraction Digit".
func Example_chargingRateFraction() {
	for _, text := range []string{"8.1", "8.15"} {
		limit, err := types.NewDecimal(text)
		if err != nil {
			fmt.Println(err)

			return
		}

		period, err := types.NewChargingSchedulePeriod(
			types.ChargingSchedulePeriodFields{
				StartPeriod: types.Integer{},
				Limit:       limit,
			},
		)
		if err != nil {
			fmt.Println(err)

			continue
		}

		fmt.Println(period.Limit().String())
	}
	// Output:
	// 8.1
	// limit: invalid value (4 bytes): accepts at most one digit fraction (e.g. 8.1) (decimal, OCPP 1.6 section 7.14)
}

// Example_checkSentinelErrors mirrors the README section
// "Error Handling with Sentinel Errors".
func Example_checkSentinelErrors() {
	_, err := types.ParseChargePointStatus("")
	if errors.Is(err, types.ErrEmptyValue) {
		fmt.Println("empty input")
	}

	_, err = types.NewInteger(math.MaxInt32 + 1)
	if errors.Is(err, types.ErrInvalidValue) {
		fmt.Println("out-of-range value")
	}
	// Output:
	// empty input
	// out-of-range value
}

// authorizeReqInput is the raw input for an Authorize.req message.
type authorizeReqInput struct {
	IdTag string
}

// authorizeReqMessage represents an OCPP 1.6 Authorize.req message.
type authorizeReqMessage struct {
	IdTag types.IdToken
}

// authorizeReq builds a validated Authorize.req message.
func authorizeReq(input authorizeReqInput) (authorizeReqMessage, error) {
	str, err := types.NewCiString20Type(input.IdTag)
	if err != nil {
		return authorizeReqMessage{}, fmt.Errorf("idTag: %w", err)
	}

	return authorizeReqMessage{IdTag: types.NewIdToken(str)}, nil
}

// Example_authorizeReq mirrors the README section
// "Example: Authorize.req".
func Example_authorizeReq() {
	msg, err := authorizeReq(authorizeReqInput{IdTag: "RFID-TAG-123"})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(msg.IdTag)

	_, err = authorizeReq(authorizeReqInput{IdTag: "RFID\tTAG"})
	fmt.Println(errors.Is(err, types.ErrInvalidValue))
	// Output:
	// RFID-TAG-123
	// true
}

// authorizeConfInput is the raw input for an Authorize.conf message.
type authorizeConfInput struct {
	Status      string
	ExpiryDate  *string // optional
	ParentIdTag *string // optional
}

// authorizeConfMessage represents an OCPP 1.6 Authorize.conf message.
type authorizeConfMessage struct {
	IdTagInfo types.IdTagInfo
}

// authorizeConf builds a validated Authorize.conf message.
func authorizeConf(input authorizeConfInput) (authorizeConfMessage, error) {
	// Build each field with its own constructor, then the class.
	status, err := types.ParseAuthorizationStatus(input.Status)
	if err != nil {
		return authorizeConfMessage{}, fmt.Errorf("status: %w", err)
	}

	fields := types.IdTagInfoFields{Status: status}

	if input.ExpiryDate != nil {
		expiryDate, err := types.NewDateTime(*input.ExpiryDate)
		if err != nil {
			return authorizeConfMessage{}, fmt.Errorf("expiryDate: %w", err)
		}

		fields.ExpiryDate = &expiryDate
	}

	if input.ParentIdTag != nil {
		ciStr, err := types.NewCiString20Type(*input.ParentIdTag)
		if err != nil {
			return authorizeConfMessage{}, fmt.Errorf("parentIdTag: %w", err)
		}

		parentIdTag := types.NewIdToken(ciStr)
		fields.ParentIdTag = &parentIdTag
	}

	info, err := types.NewIdTagInfo(fields)
	if err != nil {
		return authorizeConfMessage{}, err
	}

	return authorizeConfMessage{IdTagInfo: info}, nil
}

// Example_authorizeConf mirrors the README section
// "Example: Authorize.conf".
func Example_authorizeConf() {
	expiry := "2026-12-31T23:59:59Z"
	parent := "ParentTag001"

	msg, err := authorizeConf(authorizeConfInput{
		Status:      "Accepted",
		ExpiryDate:  &expiry,
		ParentIdTag: &parent,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(msg.IdTagInfo)
	// Output:
	// IdTagInfo{expiryDate: 2026-12-31T23:59:59Z, parentIdTag: ParentTag001, status: Accepted}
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

// Example_bootNotificationReq shows that the README struct compiles.
func Example_bootNotificationReq() {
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
