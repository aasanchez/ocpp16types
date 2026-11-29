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
	// chargingProfileSection is the section that defines ChargingProfile.
	chargingProfileSection = "7.8"
	// chargingProfilePurposeRule is the Rule of the *ValidationError for a
	// ChargingProfile without chargingProfilePurpose (section 7.8).
	chargingProfilePurposeRule = "Required. Defines the purpose of the " +
		"schedule transferred by this message."
	// chargingProfileKindRule is the Rule of the *ValidationError for a
	// ChargingProfile without chargingProfileKind (section 7.8).
	chargingProfileKindRule = "Required. Indicates the kind of schedule."
)

// ChargingProfileFields holds the validated fields of a [ChargingProfile]
// (section 7.8). Build each field with its own constructor (for example
// [NewInteger], [NewDateTime], [ParseChargingProfilePurposeType] and
// [NewChargingSchedule]); [NewChargingProfile] checks the rules that section 7.8
// adds.
type ChargingProfileFields struct {
	// ChargingProfileId is chargingProfileId, integer, 1..1. Spec:
	// "Required. Unique identifier for this profile."
	ChargingProfileId Integer
	// TransactionId is transactionId, integer, 0..1. Spec: "Optional. Only
	// valid if ChargingProfilePurpose is set to TxProfile". The constructor
	// returns an error for any other purpose.
	TransactionId *Integer
	// StackLevel is stackLevel, integer >= 0, 1..1. Spec: "Required. Value
	// determining level in hierarchy stack of profiles. Higher values have
	// precedence over lower values. Lowest level is 0."
	StackLevel Integer
	// ChargingProfilePurpose is chargingProfilePurpose,
	// [ChargingProfilePurposeType], 1..1 (section 7.10). Spec: "Required.
	// Defines the purpose of the schedule transferred by this message."
	ChargingProfilePurpose ChargingProfilePurposeType
	// ChargingProfileKind is chargingProfileKind, [ChargingProfileKindType],
	// 1..1 (section 7.9). Spec: "Required. Indicates the kind of schedule."
	ChargingProfileKind ChargingProfileKindType
	// RecurrencyKind is recurrencyKind, [RecurrencyKindType], 0..1
	// (section 7.37). Spec, as corrected by errata v4.0 item 3.56:
	// "Optional. Indicates the start point of a recurrence. SHALL only be
	// used when the field: recurrencyKind is set to: Recurring." The errata
	// text names recurrencyKind; the intended field is chargingProfileKind.
	// The constructor returns an error for any other kind. A Recurring
	// profile without RecurrencyKind is valid.
	RecurrencyKind *RecurrencyKindType
	// ValidFrom is validFrom, dateTime, 0..1. Spec: "Optional. Point in
	// time at which the profile starts to be valid. If absent, the profile
	// is valid as soon as it is received by the Charge Point."
	ValidFrom *DateTime
	// ValidTo is validTo, dateTime, 0..1. Spec: "Optional. Point in time at
	// which the profile stops to be valid. If absent, the profile is valid
	// until it is replaced by another profile."
	ValidTo *DateTime
	// ChargingSchedule is chargingSchedule, ChargingSchedule, 1..1
	// (section 7.13). Spec: "Required. Contains limits for the available
	// power or current over time."
	ChargingSchedule ChargingSchedule
}

// ChargingProfile is the OCPP 1.6 class ChargingProfile: "A ChargingProfile
// consists of a ChargingSchedule, describing the amount of power or current
// that can be delivered per time interval."
//
// Fields: chargingProfileId (integer, 1..1), transactionId (integer, 0..1),
// stackLevel (integer >= 0, 1..1), chargingProfilePurpose
// ([ChargingProfilePurposeType], 1..1), chargingProfileKind
// ([ChargingProfileKindType], 1..1), recurrencyKind ([RecurrencyKindType],
// 0..1), validFrom (dateTime, 0..1), validTo (dateTime, 0..1) and
// chargingSchedule ([ChargingSchedule], 1..1).
//
// ChargingProfile holds a list (chargingSchedule.chargingSchedulePeriod), so
// == does not compile for it. To compare two values, compare the accessors one
// by one.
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

// NewChargingProfile creates a new [ChargingProfile] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue] unless the
// rule says otherwise. The rules of section 7.8:
//   - StackLevel is "integer >=0": a negative value fails.
//   - ChargingProfilePurpose is "Required" and is a
//     [ChargingProfilePurposeType] value (section 7.10). An empty purpose
//     wraps [ErrEmptyValue].
//   - ChargingProfileKind is "Required" and is a [ChargingProfileKindType]
//     value (section 7.9). An empty kind wraps ErrEmptyValue.
//   - RecurrencyKind, when set, is a [RecurrencyKindType] value
//     (section 7.37). A RecurrencyKind that points to an empty string
//     wraps ErrEmptyValue.
//   - [ChargingSchedule] is "Required" (1..1). The zero value
//     ChargingSchedule{} fails with errors that wrap ErrEmptyValue, with
//     a Field that starts with "chargingSchedule.". A schedule from
//     [NewChargingSchedule] always passes.
//   - TransactionId is set only when ChargingProfilePurpose is TxProfile:
//     "Only valid if ChargingProfilePurpose is set to TxProfile".
//   - RecurrencyKind is set only when ChargingProfileKind is Recurring.
//     Errata v4.0 item 3.56: "SHALL only be used when the field:
//     recurrencyKind is set to: Recurring." The errata text names
//     recurrencyKind; the intended field is chargingProfileKind.
//
// The two rules that link fields run only when ChargingProfilePurpose or
// ChargingProfileKind holds a value of its enumeration, because an empty
// or unknown value already has its own error. An empty RecurrencyKind gets
// one error only, which wraps ErrEmptyValue.
//
// Not checked, because section 7.8 states no rule for them:
//   - startSchedule (section 7.13) against ChargingProfileKind. The
//     descriptions of Absolute and Recurring suggest a start point, but
//     the spec does not require startSchedule for them.
//   - ValidFrom later than ValidTo. The spec does not order them.
//
// Size: NewChargingProfile accepts a schedule with any number of periods.
// Limit the size of untrusted input before you build it; see
// NewChargingSchedule.
func NewChargingProfile(fields ChargingProfileFields) (ChargingProfile, error) {
	errs := checkChargingProfile(fields)
	if len(errs) > errCountZero {
		return ChargingProfile{}, errors.Join(errs...)
	}

	return newChargingProfile(fields), nil
}

// checkChargingProfile checks the rules of section 7.8 on fields.
//
// The rules that link fields:
//   - transactionId is "Only valid if ChargingProfilePurpose is set to
//     TxProfile".
//   - recurrencyKind is set only when chargingProfileKind is Recurring.
//     Errata v4.0 item 3.56: "SHALL only be used when the field:
//     recurrencyKind is set to: Recurring." The errata text names
//     recurrencyKind; the intended field is chargingProfileKind.
//
// The spec does not require recurrencyKind for a Recurring profile, so a
// Recurring profile without recurrencyKind is valid.
func checkChargingProfile(fields ChargingProfileFields) []error {
	var errs []error

	if fields.StackLevel.Value() < stackLevelMin {
		errs = append(errs, invalidValue(
			"stackLevel",
			integerType,
			fields.StackLevel.String(),
			"integer >=0",
			chargingProfileSection,
		))
	}

	errs = append(errs, checkChargingProfileEnums(fields)...)

	err := fields.ChargingSchedule.validate()
	if err != nil {
		errs = append(errs, inField("chargingSchedule", err))
	}

	// A rule that links two fields runs only when the field it depends on
	// holds a value of its enumeration. An empty or unknown value already
	// has its own error above, and the link cannot be judged without it.
	if fields.TransactionId != nil &&
		fields.ChargingProfilePurpose.IsValid() &&
		fields.ChargingProfilePurpose != ChargingProfilePurposeTypeTxProfile {
		errs = append(errs, invalidValue(
			"transactionId",
			integerType,
			fields.TransactionId.String(),
			"Optional. Only valid if ChargingProfilePurpose is set to "+
				"TxProfile, the transactionId MAY be used to match the "+
				"profile to a specific transaction.",
			chargingProfileSection,
		))
	}

	// An empty RecurrencyKind already has its ErrEmptyValue error, so it
	// gets no second error here.
	if fields.RecurrencyKind != nil && *fields.RecurrencyKind != "" &&
		fields.ChargingProfileKind.IsValid() &&
		fields.ChargingProfileKind != ChargingProfileKindTypeRecurring {
		errs = append(errs, invalidValue(
			"recurrencyKind",
			"RecurrencyKindType",
			string(*fields.RecurrencyKind),
			"SHALL only be used when the field: recurrencyKind is set to: "+
				"Recurring. [errata v4.0 item 3.56; the field meant is "+
				"chargingProfileKind]",
			chargingProfileSection,
		))
	}

	return errs
}

// checkChargingProfileEnums checks that the enumeration fields of a
// [ChargingProfile] hold values of their enumerations (sections 7.10, 7.9
// and 7.37).
func checkChargingProfileEnums(fields ChargingProfileFields) []error {
	var errs []error

	for _, err := range []error{
		requiredEnum(
			"chargingProfilePurpose",
			"ChargingProfilePurposeType",
			fields.ChargingProfilePurpose,
			chargingProfilePurposeRule,
			chargingProfileSection,
			"7.10",
		),
		requiredEnum(
			"chargingProfileKind",
			"ChargingProfileKindType",
			fields.ChargingProfileKind,
			chargingProfileKindRule,
			chargingProfileSection,
			"7.9",
		),
		checkOptionalEnum(
			"recurrencyKind",
			fields.RecurrencyKind,
			"RecurrencyKindType",
			"7.37",
		),
	} {
		if err != nil {
			errs = append(errs, err)
		}
	}

	return errs
}

// newChargingProfile copies checked fields into a [ChargingProfile].
func newChargingProfile(fields ChargingProfileFields) ChargingProfile {
	return ChargingProfile{
		chargingProfileId:      fields.ChargingProfileId,
		transactionId:          copyPointer(fields.TransactionId),
		stackLevel:             fields.StackLevel,
		chargingProfilePurpose: fields.ChargingProfilePurpose,
		chargingProfileKind:    fields.ChargingProfileKind,
		recurrencyKind:         copyPointer(fields.RecurrencyKind),
		validFrom:              copyPointer(fields.ValidFrom),
		validTo:                copyPointer(fields.ValidTo),
		chargingSchedule:       fields.ChargingSchedule,
	}
}

// validate reports whether the [ChargingProfile] meets the rules of
// section 7.8. It returns nil for every value from [NewChargingProfile].
//
// The zero value ChargingProfile{} does not pass. validate returns an
// error that joins one [*ValidationError] for each rule that fails:
//   - chargingProfilePurpose is "Required" (section 7.8). An empty purpose
//     wraps [ErrEmptyValue].
//   - chargingProfileKind is "Required" (section 7.8). An empty kind wraps
//     ErrEmptyValue.
//   - chargingSchedule is "Required" (section 7.8) and must pass the
//     checks of [ChargingSchedule] (section 7.13). The Field of these errors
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
		chargingProfilePurposeRule,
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
		chargingProfileKindRule,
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

// TransactionId returns a copy of transactionId (section 7.8), or nil if
// the field is absent. Spec: "Only valid if ChargingProfilePurpose is set to
// TxProfile, the transactionId MAY be used to match the profile to a
// specific transaction."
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

// RecurrencyKind returns a copy of recurrencyKind (section 7.8), or nil if
// the field is absent: "Indicates the start point of a recurrence."
func (c ChargingProfile) RecurrencyKind() *RecurrencyKindType {
	if c.recurrencyKind == nil {
		return nil
	}

	copiedRecurrencyKind := *c.recurrencyKind

	return &copiedRecurrencyKind
}

// ValidFrom returns a copy of validFrom (section 7.8), or nil if the field
// is absent. If absent, "the profile is valid as soon as it is received by
// the Charge Point."
func (c ChargingProfile) ValidFrom() *DateTime {
	if c.validFrom == nil {
		return nil
	}

	copiedValidFrom := *c.validFrom

	return &copiedValidFrom
}

// ValidTo returns a copy of validTo (section 7.8), or nil if the field is
// absent. If absent, "the profile is valid until it is replaced by another
// profile."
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

// String returns a text form of the [ChargingProfile] for debugging. It lists
// each field that is set, in spec order, under its spec field name.
// For example:
//
//	ChargingProfile{chargingProfileId: 1, stackLevel: 0, ...}
//
// The format may change between releases; do not parse it.
func (c ChargingProfile) String() string {
	result := "ChargingProfile{chargingProfileId: " +
		c.chargingProfileId.String()

	if c.transactionId != nil {
		result += ", transactionId: " + c.transactionId.String()
	}

	result += ", stackLevel: " + c.stackLevel.String()
	result += ", chargingProfilePurpose: " + c.chargingProfilePurpose.String()
	result += ", chargingProfileKind: " + c.chargingProfileKind.String()

	if c.recurrencyKind != nil {
		result += ", recurrencyKind: " + c.recurrencyKind.String()
	}

	if c.validFrom != nil {
		result += ", validFrom: " + c.validFrom.String()
	}

	if c.validTo != nil {
		result += ", validTo: " + c.validTo.String()
	}

	result += ", chargingSchedule: " + c.chargingSchedule.String()
	result += "}"

	return result
}
