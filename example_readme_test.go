//go:build !functional && !integration

package ocpp16types_test

// The examples in this file mirror the code blocks in README.md, and show
// on pkg.go.dev as package examples named by task. If you change one,
// change the other, so the README always compiles.

import (
	"errors"
	"fmt"

	types "github.com/evcorehq/ocpp16types"
)

// Example_createCiString builds a CiString20Type, the type of an idTag or a
// chargePointModel, from text. It runs the code of the README section
// "Creating a CiString".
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

// Example_compareCiStrings compares two idTags that differ only in case.
// CiString types and IdToken are case insensitive (sections 2.2 and 7.28),
// so use Equal, not ==. It runs the code of the README section "Comparing
// CiStrings".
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

// Example_parseEnumeration uses an enumeration constant and parses a value
// that arrived as text. It runs the code of the README section "Working
// with Enumerations".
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

// Example_buildIdTagInfo builds an IdTagInfo (section 7.27) with its two
// optional fields. It runs the code of the README section "Building an
// IdTagInfo with Optional Fields".
func Example_buildIdTagInfo() {
	expiryDate, err := types.NewDateTime("2026-12-31T23:59:59Z")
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
		ExpiryDate:  &expiryDate,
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

// Example_readOptionalField reads an optional field: the accessor returns
// nil when the field is absent. It runs the code of the README section
// "Reading Optional Fields".
func Example_readOptionalField() {
	info, err := types.NewIdTagInfo(types.IdTagInfoFields{
		ExpiryDate:  nil,
		ParentIdTag: nil,
		Status:      types.AuthorizationStatusAccepted,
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

// Example_chargingRateFraction checks the rule "Accepts at most one digit
// fraction (e.g. 8.1)." on limit (section 7.14). It runs the code of the
// README section "Charging Rates with One Fraction Digit".
func Example_chargingRateFraction() {
	for _, text := range []string{"8.1", "8.15"} {
		limit, err := types.NewDecimal(text)
		if err != nil {
			fmt.Println(err)

			return
		}

		period, err := types.NewChargingSchedulePeriod(
			types.ChargingSchedulePeriodFields{
				StartPeriod:  types.Integer{},
				Limit:        limit,
				NumberPhases: nil,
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

// Example_checkSentinelErrors tells an empty input (ErrEmptyValue) from a
// wrong input (ErrInvalidValue). It runs the code of the README section
// "Error Handling".
func Example_checkSentinelErrors() {
	_, err := types.ParseChargePointStatus("")
	if errors.Is(err, types.ErrEmptyValue) {
		fmt.Println("empty input")
	}

	_, err = types.ParseChargePointStatus("Busy")
	if errors.Is(err, types.ErrInvalidValue) {
		fmt.Println("invalid value")
	}
	// Output:
	// empty input
	// invalid value
}

// Example_authorizeReq shows how a message package uses ocpp16types: the
// Authorize.req message (section 6.1) holds its idTag as an IdToken. It
// runs the code of the README section "Example: Authorize.req".
func Example_authorizeReq() {
	// AuthorizeReq is an OCPP 1.6 Authorize.req message (section 6.1).
	type AuthorizeReq struct {
		IdTag types.IdToken // idTag, IdToken, 1..1
	}

	idTagText, err := types.NewCiString20Type("RFID-TAG-123")
	if err != nil {
		fmt.Println(err)

		return
	}

	req := AuthorizeReq{IdTag: types.NewIdToken(idTagText)}
	fmt.Println(req.IdTag)

	// A tab is not printable ASCII (section 2.2).
	_, err = types.NewCiString20Type("RFID\tTAG")
	fmt.Println(errors.Is(err, types.ErrInvalidValue))
	// Output:
	// RFID-TAG-123
	// true
}

// Example_authorizeConf shows how a message package takes an IdTagInfo
// (section 7.27) for the Authorize.conf message (section 6.2), and rejects
// the zero IdTagInfo, which has no status. It runs the code of the README
// section "Example: Authorize.conf".
func Example_authorizeConf() {
	// AuthorizeConf is an OCPP 1.6 Authorize.conf message (section 6.2).
	type AuthorizeConf struct {
		IdTagInfo types.IdTagInfo // idTagInfo, IdTagInfo, 1..1
	}

	newAuthorizeConf := func(idTagInfo types.IdTagInfo) (AuthorizeConf, error) {
		// The zero IdTagInfo has no status, which section 7.27 requires.
		if !idTagInfo.Status().IsValid() {
			return AuthorizeConf{}, &types.ValidationError{
				Field: "idTagInfo.status",
				Type:  "AuthorizationStatus",
				Value: "",
				Rule: "Required. This contains whether the idTag has been " +
					"accepted or not by the Central System.",
				Section: "7.27",
				Err:     types.ErrEmptyValue,
			}
		}

		return AuthorizeConf{IdTagInfo: idTagInfo}, nil
	}

	expiryDate, err := types.NewDateTime("2026-12-31T23:59:59Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	parentText, err := types.NewCiString20Type("ParentTag001")
	if err != nil {
		fmt.Println(err)

		return
	}

	parentIdTag := types.NewIdToken(parentText)

	info, err := types.NewIdTagInfo(types.IdTagInfoFields{
		ExpiryDate:  &expiryDate,
		ParentIdTag: &parentIdTag,
		Status:      types.AuthorizationStatusAccepted,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	conf, err := newAuthorizeConf(info)
	fmt.Println(conf.IdTagInfo, err)

	_, err = newAuthorizeConf(types.IdTagInfo{})
	fmt.Println(err)
	// Output:
	// IdTagInfo{expiryDate: 2026-12-31T23:59:59Z, parentIdTag: ParentTag001, status: Accepted} <nil>
	// idTagInfo.status: value cannot be empty: this contains whether the idTag has been accepted or not by the Central System (AuthorizationStatus, OCPP 1.6 section 7.27)
}

// Example_bootNotificationReq shows how the CiString types compose into a
// message with required and optional fields: BootNotification.req
// (section 6.3). It runs the code of the README section "Example:
// BootNotification.req struct".
func Example_bootNotificationReq() {
	// BootNotificationReq is an OCPP 1.6 BootNotification.req message
	// (section 6.3).
	type BootNotificationReq struct {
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

	msg := BootNotificationReq{
		ChargePointVendor:       vendor,
		ChargePointModel:        model,
		ChargePointSerialNumber: nil,
		ChargeBoxSerialNumber:   nil,
		FirmwareVersion:         nil,
		Iccid:                   nil,
		Imsi:                    nil,
		MeterType:               nil,
		MeterSerialNumber:       nil,
	}

	fmt.Println(
		msg.ChargePointVendor,
		msg.ChargePointModel,
		msg.FirmwareVersion == nil,
	)
	// Output:
	// VendorX ModelY true
}
