package ocpp16types

import (
	"errors"
	"fmt"
	"strconv"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingProfile)(nil)

const (
	// errCountZero is the empty error count.
	errCountZero = 0
	// stackLevelMin is the minimum valid stack level.
	stackLevelMin = 0
	// chargingProfileSection is the section that defines ChargingProfile.
	chargingProfileSection = "7.8"
)

// ChargingProfileInput holds the raw fields of a ChargingProfile
// (section 7.8). NewChargingProfile validates them.
type ChargingProfileInput struct {
	// ChargingProfileId is chargingProfileId, integer, 1..1. Spec:
	// "Required. Unique identifier for this profile."
	ChargingProfileId int
	// TransactionId is transactionId, integer, 0..1. Spec: "Optional. Only
	// valid if ChargingProfilePurpose is set to TxProfile". The constructor
	// returns an error for any other purpose.
	TransactionId *int
	// StackLevel is stackLevel, integer >= 0, 1..1. Spec: "Required. Value
	// determining level in hierarchy stack of profiles. Higher values have
	// precedence over lower values. Lowest level is 0."
	StackLevel int
	// ChargingProfilePurpose is chargingProfilePurpose,
	// ChargingProfilePurposeType, 1..1 (section 7.10). Spec: "Required.
	// Defines the purpose of the schedule transferred by this message."
	ChargingProfilePurpose string
	// ChargingProfileKind is chargingProfileKind, ChargingProfileKindType,
	// 1..1 (section 7.9). Spec: "Required. Indicates the kind of schedule."
	ChargingProfileKind string
	// RecurrencyKind is recurrencyKind, RecurrencyKindType, 0..1
	// (section 7.37). Spec, as corrected by errata v4.0 item 3.56:
	// "Optional. Indicates the start point of a recurrence. SHALL only be
	// used when the field: recurrencyKind is set to: Recurring." The errata
	// text names recurrencyKind; the intended field is chargingProfileKind.
	// The constructor returns an error for any other kind. A Recurring
	// profile without RecurrencyKind is valid.
	RecurrencyKind *string
	// ValidFrom is validFrom, dateTime, 0..1, as an RFC 3339 string
	// (section 3.15). Spec: "Optional. Point in time at which the profile
	// starts to be valid. If absent, the profile is valid as soon as it is
	// received by the Charge Point."
	ValidFrom *string
	// ValidTo is validTo, dateTime, 0..1, as an RFC 3339 string
	// (section 3.15). Spec: "Optional. Point in time at which the profile
	// stops to be valid. If absent, the profile is valid until it is
	// replaced by another profile."
	ValidTo *string
	// ChargingSchedule is chargingSchedule, ChargingSchedule, 1..1
	// (section 7.13). Spec: "Required. Contains limits for the available
	// power or current over time."
	ChargingSchedule ChargingScheduleInput
}

// ChargingProfile is the OCPP 1.6 class ChargingProfile: "A ChargingProfile
// consists of a ChargingSchedule, describing the amount of power or current
// that can be delivered per time interval."
//
// Fields: chargingProfileId (integer, 1..1), transactionId (integer, 0..1),
// stackLevel (integer >= 0, 1..1), chargingProfilePurpose
// (ChargingProfilePurposeType, 1..1), chargingProfileKind
// (ChargingProfileKindType, 1..1), recurrencyKind (RecurrencyKindType,
// 0..1), validFrom (dateTime, 0..1), validTo (dateTime, 0..1) and
// chargingSchedule (ChargingSchedule, 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 7.8 ChargingProfile, with errata v4.0
// item 3.56.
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
//
// The Field of an error in the schedule starts with "chargingSchedule.", for
// example "chargingSchedule.chargingSchedulePeriod[0].limit".
//
// It checks every field and returns an error that joins one
// *ValidationError for each rule that fails (see ValidationErrors). Each
// one wraps ErrInvalidValue unless stated otherwise. The rules:
//   - ChargingProfileId and TransactionId (when set) are integers: they
//     must fit the Integer range (-2147483648 to 2147483647).
//   - StackLevel is "integer >=0": a negative value fails.
//   - ChargingProfilePurpose is a ChargingProfilePurposeType value
//     (section 7.10).
//   - ChargingProfileKind is a ChargingProfileKindType value (section 7.9).
//   - RecurrencyKind, when set, is a RecurrencyKindType value
//     (section 7.37).
//   - ValidFrom and ValidTo, when set, are valid dateTime values
//     (section 3.15).
//   - ChargingSchedule is a valid ChargingSchedule (section 7.13); see
//     NewChargingSchedule.
//   - TransactionId is set only when ChargingProfilePurpose is TxProfile:
//     "Only valid if ChargingProfilePurpose is set to TxProfile".
//   - RecurrencyKind is set only when ChargingProfileKind is Recurring.
//     Errata v4.0 item 3.56: "SHALL only be used when the field:
//     recurrencyKind is set to: Recurring." The errata text names
//     recurrencyKind; the intended field is chargingProfileKind.
//
// Size: NewChargingProfile accepts a schedule with any number of periods
// and reports one error for each rule that fails. Limit the size of
// untrusted input before you call it; see NewChargingSchedule.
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
			errs = append(errs, inField("transactionId", err))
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
			errs = append(errs, invalidEnum(
				"recurrencyKind",
				"RecurrencyKindType",
				*input.RecurrencyKind,
				"7.37",
			))
		} else {
			recurrencyKind = &rk
		}
	}

	var validFrom *DateTime

	if input.ValidFrom != nil {
		vf, err := NewDateTime(*input.ValidFrom)
		if err != nil {
			errs = append(errs, inField("validFrom", err))
		} else {
			validFrom = &vf
		}
	}

	var validTo *DateTime

	if input.ValidTo != nil {
		vt, err := NewDateTime(*input.ValidTo)
		if err != nil {
			errs = append(errs, inField("validTo", err))
		} else {
			validTo = &vt
		}
	}

	chargingSchedule, err := NewChargingSchedule(input.ChargingSchedule)
	if err != nil {
		errs = append(errs, inField("chargingSchedule", err))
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
//   - recurrencyKind is set only when chargingProfileKind is Recurring.
//     Errata v4.0 item 3.56: "SHALL only be used when the field:
//     recurrencyKind is set to: Recurring." The errata text names
//     recurrencyKind; the intended field is chargingProfileKind.
//
// The spec does not require recurrencyKind for a Recurring profile, so a
// Recurring profile without recurrencyKind is valid.
func validateChargingProfileRules(input ChargingProfileInput) []error {
	var errs []error

	if input.TransactionId != nil &&
		ChargingProfilePurposeType(input.ChargingProfilePurpose) != ChargingProfilePurposeTxProfile {
		errs = append(errs, invalidValue(
			"transactionId",
			integerType,
			strconv.Itoa(*input.TransactionId),
			"Only valid if ChargingProfilePurpose is set to TxProfile",
			chargingProfileSection,
		))
	}

	if input.RecurrencyKind != nil &&
		ChargingProfileKindType(input.ChargingProfileKind) !=
			ChargingProfileKindRecurring {
		errs = append(errs, invalidValue(
			"recurrencyKind",
			"RecurrencyKindType",
			*input.RecurrencyKind,
			"SHALL only be used when chargingProfileKind is Recurring "+
				"(errata 3.56)",
			chargingProfileSection,
		))
	}

	return errs
}

// validateChargingProfileId validates chargingProfileId (section 7.8).
func validateChargingProfileId(id int) (Integer, error) {
	profileId, err := NewInteger(id)
	if err != nil {
		return Integer{}, inField("chargingProfileId", err)
	}

	return profileId, nil
}

// validateStackLevel validates the stack level.
func validateStackLevel(level int) (Integer, error) {
	if level < stackLevelMin {
		return Integer{}, invalidValue(
			"stackLevel",
			integerType,
			strconv.Itoa(level),
			"integer >= 0",
			chargingProfileSection,
		)
	}

	stackLevel, err := NewInteger(level)
	if err != nil {
		return Integer{}, inField("stackLevel", err)
	}

	return stackLevel, nil
}

// validateChargingProfilePurpose validates the charging profile purpose.
func validateChargingProfilePurpose(
	purpose string,
) (ChargingProfilePurposeType, error) {
	purposeType := ChargingProfilePurposeType(purpose)
	if !purposeType.IsValid() {
		return "", invalidEnum(
			"chargingProfilePurpose",
			"ChargingProfilePurposeType",
			purpose,
			"7.10",
		)
	}

	return purposeType, nil
}

// validateChargingProfileKind validates the charging profile kind.
func validateChargingProfileKind(kind string) (ChargingProfileKindType, error) {
	kindType := ChargingProfileKindType(kind)
	if !kindType.IsValid() {
		return "", invalidEnum(
			"chargingProfileKind",
			"ChargingProfileKindType",
			kind,
			"7.9",
		)
	}

	return kindType, nil
}

// validate reports whether the ChargingProfile meets the rules of
// section 7.8. It returns nil for every value from NewChargingProfile.
//
// The zero value ChargingProfile{} does not pass. validate returns an
// error that joins one *ValidationError for each rule that fails:
//   - chargingProfilePurpose is "Required" (section 7.8). An empty purpose
//     wraps ErrEmptyValue.
//   - chargingProfileKind is "Required" (section 7.8). An empty kind wraps
//     ErrEmptyValue.
//   - chargingSchedule is "Required" (section 7.8) and must pass the
//     checks of ChargingSchedule (section 7.13). The Field of these errors
//     starts with "chargingSchedule.", for example
//     "chargingSchedule.chargingRateUnit".
//
// The zero value has chargingProfileId 0 and stackLevel 0. Both are valid
// (section 7.8), so validate does not report them. validate never panics.
func (c ChargingProfile) validate() error {
	var errs []error

	err := requiredEnum(
		"chargingProfilePurpose",
		"ChargingProfilePurposeType",
		c.chargingProfilePurpose,
		"Required. Defines the purpose of the schedule transferred by "+
			"this message.",
		chargingProfileSection,
		"7.10",
	)
	if err != nil {
		errs = append(errs, err)
	}

	err = requiredEnum(
		"chargingProfileKind",
		"ChargingProfileKindType",
		c.chargingProfileKind,
		"Required. Indicates the kind of schedule.",
		chargingProfileSection,
		"7.9",
	)
	if err != nil {
		errs = append(errs, err)
	}

	err = c.chargingSchedule.validate()
	if err != nil {
		errs = append(errs, inField("chargingSchedule", err))
	}

	return errors.Join(errs...)
}

// ChargingProfileId returns chargingProfileId (section 7.8): "Unique
// identifier for this profile."
func (c ChargingProfile) ChargingProfileId() Integer {
	return c.chargingProfileId
}

// TransactionId returns transactionId (section 7.8), or nil if the field is
// absent. Spec: "Only valid if ChargingProfilePurpose is set to TxProfile,
// the transactionId MAY be used to match the profile to a specific
// transaction."
func (c ChargingProfile) TransactionId() *Integer {
	if c.transactionId == nil {
		return nil
	}

	copiedTransactionId := *c.transactionId

	return &copiedTransactionId
}

// StackLevel returns stackLevel (section 7.8): "Value determining level in
// hierarchy stack of profiles. Higher values have precedence over lower
// values. Lowest level is 0."
func (c ChargingProfile) StackLevel() Integer {
	return c.stackLevel
}

// ChargingProfilePurpose returns chargingProfilePurpose (section 7.8):
// "Defines the purpose of the schedule transferred by this message."
func (c ChargingProfile) ChargingProfilePurpose() ChargingProfilePurposeType {
	return c.chargingProfilePurpose
}

// ChargingProfileKind returns chargingProfileKind (section 7.8): "Indicates
// the kind of schedule."
func (c ChargingProfile) ChargingProfileKind() ChargingProfileKindType {
	return c.chargingProfileKind
}

// RecurrencyKind returns recurrencyKind (section 7.8), or nil if the field
// is absent: "Indicates the start point of a recurrence."
func (c ChargingProfile) RecurrencyKind() *RecurrencyKindType {
	if c.recurrencyKind == nil {
		return nil
	}

	copiedRecurrencyKind := *c.recurrencyKind

	return &copiedRecurrencyKind
}

// ValidFrom returns validFrom (section 7.8), or nil if the field is absent.
// If absent, "the profile is valid as soon as it is received by the Charge
// Point."
func (c ChargingProfile) ValidFrom() *DateTime {
	if c.validFrom == nil {
		return nil
	}

	copiedValidFrom := *c.validFrom

	return &copiedValidFrom
}

// ValidTo returns validTo (section 7.8), or nil if the field is absent. If
// absent, "the profile is valid until it is replaced by another profile."
func (c ChargingProfile) ValidTo() *DateTime {
	if c.validTo == nil {
		return nil
	}

	copiedValidTo := *c.validTo

	return &copiedValidTo
}

// ChargingSchedule returns chargingSchedule (section 7.8): "Contains limits
// for the available power or current over time."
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
