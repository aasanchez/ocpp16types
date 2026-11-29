package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ChargingProfilePurposeType("")

// ChargingProfilePurposeType represents the purpose of a charging profile
// as defined in OCPP 1.6.
type ChargingProfilePurposeType string

// Alias for shorter constant names within this package.
type cppt = ChargingProfilePurposeType

// ChargingProfilePurposeType enumeration values as defined in OCPP 1.6.
const (
	// ChargingProfilePurposeChargePointMaxProfile limits the overall power of
	// the Charge Point.
	ChargingProfilePurposeChargePointMaxProfile cppt = "ChargePointMaxProfile"
	// ChargingProfilePurposeTxDefaultProfile is the default profile for
	// transactions.
	ChargingProfilePurposeTxDefaultProfile cppt = "TxDefaultProfile"
	// ChargingProfilePurposeTxProfile is for a specific transaction.
	ChargingProfilePurposeTxProfile cppt = "TxProfile"
)

// IsValid checks if the ChargingProfilePurposeType value is valid per OCPP 1.6.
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

// String returns the string representation of ChargingProfilePurposeType.
func (c ChargingProfilePurposeType) String() string {
	return string(c)
}

// ParseChargingProfilePurposeType returns the ChargingProfilePurposeType whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.10. The match is case-sensitive and
// input is not trimmed. For example, ParseChargingProfilePurposeType("ChargePointMaxProfile") returns
// ChargingProfilePurposeChargePointMaxProfile, but ParseChargingProfilePurposeType("chargepointmaxprofile") returns an error.
//
// ParseChargingProfilePurposeType returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the ChargingProfilePurposeType values. This includes an empty input.
func ParseChargingProfilePurposeType(input string) (ChargingProfilePurposeType, error) {
	return parseEnum[ChargingProfilePurposeType](input, "ChargingProfilePurposeType", "7.10")
}
