package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ChargingProfilePurposeType("")

// ChargingProfilePurposeType is the OCPP 1.6 enumeration
// ChargingProfilePurposeType: "Purpose of the charging profile, as used in:
// ChargingProfile."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.10 ChargingProfilePurposeType.
type ChargingProfilePurposeType string

// Alias for shorter constant names within this package.
type cppt = ChargingProfilePurposeType

// ChargingProfilePurposeType values, as defined in OCPP 1.6 Edition 2,
// section 7.10.
const (
	// ChargingProfilePurposeChargePointMaxProfile is
	// "ChargePointMaxProfile": "Configuration for the maximum power or
	// current available for an entire Charge Point."
	ChargingProfilePurposeChargePointMaxProfile cppt = "ChargePointMaxProfile"
	// ChargingProfilePurposeTxDefaultProfile is "TxDefaultProfile":
	// "Default profile that can be configured in the Charge Point. When
	// a new transaction is started, this profile SHALL be used, unless
	// it was a transaction that was started by a
	// RemoteStartTransaction.req with a ChargeProfile that is accepted
	// by the Charge Point."
	ChargingProfilePurposeTxDefaultProfile cppt = "TxDefaultProfile"
	// ChargingProfilePurposeTxProfile is "TxProfile": "Profile with
	// constraints to be imposed by the Charge Point on the current
	// transaction, or on a new transaction when this is started via a
	// RemoteStartTransaction.req with a ChargeProfile. A profile with
	// this purpose SHALL cease to be valid when the transaction
	// terminates."
	ChargingProfilePurposeTxProfile cppt = "TxProfile"
)

// IsValid reports whether the value is one of the ChargingProfilePurposeType
// values in OCPP 1.6 Edition 2, section 7.10.
func (c ChargingProfilePurposeType) IsValid() bool {
	switch c {
	case ChargingProfilePurposeChargePointMaxProfile,
		ChargingProfilePurposeTxDefaultProfile,
		ChargingProfilePurposeTxProfile:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ChargingProfilePurposeType) String() string {
	return string(c)
}

// ParseChargingProfilePurposeType returns the ChargingProfilePurposeType whose
// value is exactly input, as spelled in OCPP 1.6 Edition 2, section 7.10. The
// match is case-sensitive and input is not trimmed. For example,
// ParseChargingProfilePurposeType("ChargePointMaxProfile") returns
// ChargingProfilePurposeChargePointMaxProfile, but
// ParseChargingProfilePurposeType("chargepointmaxprofile") returns an error.
//
// ParseChargingProfilePurposeType returns a *ValidationError that wraps
// ErrInvalidValue if input is not one of the ChargingProfilePurposeType values.
// This includes an empty input.
func ParseChargingProfilePurposeType(input string) (ChargingProfilePurposeType, error) {
	return parseEnum[ChargingProfilePurposeType](input, "ChargingProfilePurposeType", "7.10")
}
