package ocpp16types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingProfile)(nil)

const (
	// errCountZero is the empty error count.
	errCountZero = 0
	// stackLevelMin is the minimum valid stack level.
	stackLevelMin = 0
)

// ChargingProfileInput represents the raw input data for creating a
// ChargingProfile. The constructor NewChargingProfile validates all fields
// automatically.
type ChargingProfileInput struct {
	// Required: Unique identifier of this profile
	ChargingProfileId int
	// Optional: Only valid if ChargingProfilePurpose is TxProfile. The
	// constructor returns an error for any other purpose.
	TransactionId *int
	// Required: Value determining level in hierarchy stack of profiles
	StackLevel int
	// Required: Defines the purpose of the schedule
	ChargingProfilePurpose string
	// Required: Indicates the kind of schedule
	ChargingProfileKind string
	// Optional: Indicates the start point of a recurrence. Only valid if
	// ChargingProfileKind is Recurring (OCPP 1.6 section 7.8, errata 3.56).
	// The constructor returns an error for any other kind. A Recurring
	// profile without RecurrencyKind is valid.
	RecurrencyKind *string
	// Optional: Point in time at which the profile starts to be valid
	// (RFC3339 format)
	ValidFrom *string
	// Optional: Point in time at which the profile stops to be valid
	// (RFC3339 format)
	ValidTo *string
	// Required: Contains limits for the available power or current over time
	ChargingSchedule ChargingScheduleInput
}

// ChargingProfile represents a charging profile as defined in OCPP 1.6.
type ChargingProfile struct {
	chargingProfileId      Integer
	transactionId          *Integer
	stackLevel             Integer
	chargingProfilePurpose ChargingProfilePurposeType
	chargingProfileKind    ChargingProfileKindType
	recurrencyKind         *RecurrencyKindType
	validFrom              *DateTime
	validTo                *DateTime
	chargingSchedule       ChargingSchedule
}

// NewChargingProfile creates a new ChargingProfile from input.
// Returns an error if:
//   - ChargingProfileId is outside the Integer range (-2147483648 to
//     2147483647)
//   - TransactionId (if provided) is outside the Integer range
//   - StackLevel is negative (7.8: "integer >= 0") or exceeds 2147483647
//   - ChargingProfilePurpose is not a valid value
//   - ChargingProfileKind is not a valid value
//   - RecurrencyKind (if provided) is not a valid value
//   - ValidFrom (if provided) is not a valid RFC3339 timestamp
//   - ValidTo (if provided) is not a valid RFC3339 timestamp
//   - ChargingSchedule is invalid
//   - TransactionId is provided and ChargingProfilePurpose is not TxProfile
//   - RecurrencyKind is provided and ChargingProfileKind is not Recurring
func NewChargingProfile(input ChargingProfileInput) (ChargingProfile, error) {
	var errs []error

	chargingProfileId, err := validateChargingProfileId(input.ChargingProfileId)
	if err != nil {
		errs = append(errs, err)
	}

	var transactionId *Integer

	if input.TransactionId != nil {
		txId, err := NewInteger(*input.TransactionId)
		if err != nil {
			errs = append(errs, fmt.Errorf("transactionId: %w", err))
		} else {
			transactionId = &txId
		}
	}

	stackLevel, err := validateStackLevel(input.StackLevel)
	if err != nil {
		errs = append(errs, err)
	}

	purpose, err := validateChargingProfilePurpose(input.ChargingProfilePurpose)
	if err != nil {
		errs = append(errs, err)
	}

	kind, err := validateChargingProfileKind(input.ChargingProfileKind)
	if err != nil {
		errs = append(errs, err)
	}

	var recurrencyKind *RecurrencyKindType

	if input.RecurrencyKind != nil {
		rk := RecurrencyKindType(*input.RecurrencyKind)
		if !rk.IsValid() {
			errs = append(errs, fmt.Errorf("recurrencyKind: %w", ErrInvalidValue))
		} else {
			recurrencyKind = &rk
		}
	}

	var validFrom *DateTime

	if input.ValidFrom != nil {
		vf, err := NewDateTime(*input.ValidFrom)
		if err != nil {
			errs = append(errs, fmt.Errorf("validFrom: %w", err))
		} else {
			validFrom = &vf
		}
	}

	var validTo *DateTime

	if input.ValidTo != nil {
		vt, err := NewDateTime(*input.ValidTo)
		if err != nil {
			errs = append(errs, fmt.Errorf("validTo: %w", err))
		} else {
			validTo = &vt
		}
	}

	chargingSchedule, err := NewChargingSchedule(input.ChargingSchedule)
	if err != nil {
		errs = append(errs, fmt.Errorf("chargingSchedule: %w", err))
	}

	errs = append(errs, validateChargingProfileRules(input)...)

	if len(errs) > errCountZero {
		return ChargingProfile{}, errors.Join(errs...)
	}

	return ChargingProfile{
		chargingProfileId:      chargingProfileId,
		transactionId:          transactionId,
		stackLevel:             stackLevel,
		chargingProfilePurpose: purpose,
		chargingProfileKind:    kind,
		recurrencyKind:         recurrencyKind,
		validFrom:              validFrom,
		validTo:                validTo,
		chargingSchedule:       chargingSchedule,
	}, nil
}

// validateChargingProfileRules checks the rules in OCPP 1.6 section 7.8
// that link fields of a charging profile:
//   - transactionId is "Only valid if ChargingProfilePurpose is set to
//     TxProfile".
//   - recurrencyKind "SHALL only be used" when chargingProfileKind is
//     Recurring (errata 3.56). The errata text names the field
//     recurrencyKind twice; the intended field is chargingProfileKind.
//
// The spec does not require recurrencyKind for a Recurring profile, so a
// Recurring profile without recurrencyKind is valid.
func validateChargingProfileRules(input ChargingProfileInput) []error {
	var errs []error

	if input.TransactionId != nil &&
		ChargingProfilePurposeType(input.ChargingProfilePurpose) != ChargingProfilePurposeTxProfile {
		errs = append(errs, fmt.Errorf(
			"transactionId: %w: only allowed when chargingProfilePurpose is %s",
			ErrInvalidValue,
			ChargingProfilePurposeTxProfile,
		))
	}

	if input.RecurrencyKind != nil &&
		ChargingProfileKindType(input.ChargingProfileKind) !=
			ChargingProfileKindRecurring {
		errs = append(errs, fmt.Errorf(
			"recurrencyKind: %w: only allowed when chargingProfileKind is %s",
			ErrInvalidValue,
			ChargingProfileKindRecurring,
		))
	}

	return errs
}

// validateChargingProfileId validates chargingProfileId (OCPP 1.6, 7.8).
func validateChargingProfileId(id int) (Integer, error) {
	profileId, err := NewInteger(id)
	if err != nil {
		return Integer{}, fmt.Errorf("chargingProfileId: %w", err)
	}

	return profileId, nil
}

// validateStackLevel validates the stack level.
func validateStackLevel(level int) (Integer, error) {
	if level < stackLevelMin {
		return Integer{}, fmt.Errorf("stackLevel: %w", ErrInvalidValue)
	}

	stackLevel, err := NewInteger(level)
	if err != nil {
		return Integer{}, fmt.Errorf("stackLevel: %w", err)
	}

	return stackLevel, nil
}

// validateChargingProfilePurpose validates the charging profile purpose.
func validateChargingProfilePurpose(
	purpose string,
) (ChargingProfilePurposeType, error) {
	purposeType := ChargingProfilePurposeType(purpose)
	if !purposeType.IsValid() {
		return "", fmt.Errorf("chargingProfilePurpose: %w", ErrInvalidValue)
	}

	return purposeType, nil
}

// validateChargingProfileKind validates the charging profile kind.
func validateChargingProfileKind(kind string) (ChargingProfileKindType, error) {
	kindType := ChargingProfileKindType(kind)
	if !kindType.IsValid() {
		return "", fmt.Errorf("chargingProfileKind: %w", ErrInvalidValue)
	}

	return kindType, nil
}

// ChargingProfileId returns chargingProfileId (OCPP 1.6, 7.8): "Unique
// identifier for this profile."
func (c ChargingProfile) ChargingProfileId() Integer {
	return c.chargingProfileId
}

// TransactionId returns transactionId (OCPP 1.6, 7.8), or nil if not set.
// The spec says: "Only valid if ChargingProfilePurpose is set to TxProfile,
// the transactionId MAY be used to match the profile to a specific
// transaction."
func (c ChargingProfile) TransactionId() *Integer {
	if c.transactionId == nil {
		return nil
	}

	copiedTransactionId := *c.transactionId

	return &copiedTransactionId
}

// StackLevel returns the stack level of this profile.
func (c ChargingProfile) StackLevel() Integer {
	return c.stackLevel
}

// ChargingProfilePurpose returns the purpose of this profile.
func (c ChargingProfile) ChargingProfilePurpose() ChargingProfilePurposeType {
	return c.chargingProfilePurpose
}

// ChargingProfileKind returns the kind of this profile.
func (c ChargingProfile) ChargingProfileKind() ChargingProfileKindType {
	return c.chargingProfileKind
}

// RecurrencyKind returns the recurrency kind, or nil if not specified.
func (c ChargingProfile) RecurrencyKind() *RecurrencyKindType {
	if c.recurrencyKind == nil {
		return nil
	}

	copiedRecurrencyKind := *c.recurrencyKind

	return &copiedRecurrencyKind
}

// ValidFrom returns the valid from timestamp, or nil if not specified.
func (c ChargingProfile) ValidFrom() *DateTime {
	if c.validFrom == nil {
		return nil
	}

	copiedValidFrom := *c.validFrom

	return &copiedValidFrom
}

// ValidTo returns the valid to timestamp, or nil if not specified.
func (c ChargingProfile) ValidTo() *DateTime {
	if c.validTo == nil {
		return nil
	}

	copiedValidTo := *c.validTo

	return &copiedValidTo
}

// ChargingSchedule returns the charging schedule for this profile.
func (c ChargingProfile) ChargingSchedule() ChargingSchedule {
	return c.chargingSchedule
}

// String implements the fmt.Stringer interface, returning a human-readable
// representation of the ChargingProfile for debugging purposes.
func (c ChargingProfile) String() string {
	result := "ChargingProfile{Id: " + c.chargingProfileId.String()
	result += ", Purpose: " + c.chargingProfilePurpose.String()
	result += ", Kind: " + c.chargingProfileKind.String()
	result += ", StackLevel: " + c.stackLevel.String()

	if c.transactionId != nil {
		result += ", TransactionId: " + c.transactionId.String()
	}

	if c.recurrencyKind != nil {
		result += ", RecurrencyKind: " + c.recurrencyKind.String()
	}

	if c.validFrom != nil {
		result += ", ValidFrom: " + c.validFrom.String()
	}

	if c.validTo != nil {
		result += ", ValidTo: " + c.validTo.String()
	}

	result += "}"

	return result
}
