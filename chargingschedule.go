package ocpp16types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingSchedule)(nil)

const (
	// chargingScheduleSection is the section of OCPP 1.6 that defines
	// ChargingSchedule.
	chargingScheduleSection = "7.13"
	// periodsLenZero is the empty periods length.
	periodsLenZero = 0
	// firstPeriodIndex is the index of the first ChargingSchedulePeriod.
	firstPeriodIndex = 0
	// firstStartPeriod is the only valid startPeriod of the first
	// ChargingSchedulePeriod (OCPP 1.6 section 7.13, errata v4.0 4.17).
	firstStartPeriod = 0
	// firstStartPeriodRule is the Rule of the *ValidationError for a first
	// ChargingSchedulePeriod that does not start at 0.
	firstStartPeriodRule = "The startPeriod of the first " +
		"ChargingSchedulePeriod SHALL always be 0. [errata v4.0 item 4.17]"
	// chargingRateUnitRule is the Rule of the *ValidationError for a
	// ChargingSchedule without chargingRateUnit (section 7.13).
	chargingRateUnitRule = "Required. The unit of measure Limit is " +
		"expressed in."
	// schedulePeriodRequiredRule is the Rule of the *ValidationError for a
	// ChargingSchedule without chargingSchedulePeriod (section 7.13).
	schedulePeriodRequiredRule = "Required. List of ChargingSchedulePeriod " +
		"elements defining maximum power or current usage over time. " +
		"[cardinality 1..*]"
)

// ChargingScheduleFields holds the validated fields of a [ChargingSchedule]
// (section 7.13). Build each field with its own constructor;
// [NewChargingSchedule] checks the rules that section 7.13 adds.
type ChargingScheduleFields struct {
	// Duration is duration, integer, 0..1. Spec: "Optional. Duration of the
	// charging schedule in seconds. If the duration is left empty, the last
	// period will continue indefinitely or until end of the transaction in
	// case startSchedule is absent."
	Duration *Integer
	// StartSchedule is startSchedule, dateTime, 0..1. Spec: "Optional.
	// Starting point of an absolute schedule. If absent the schedule will
	// be relative to start of charging." Errata v4.0 item 3.57 adds: "When
	// ChargingSchedule is used as part of a GetCompositeSchedule.conf
	// message, then this field must be omitted." That rule depends on the
	// message, so the message library checks it, not NewChargingSchedule.
	StartSchedule *DateTime
	// ChargingRateUnit is chargingRateUnit, [ChargingRateUnitType], 1..1
	// (section 7.12). Spec: "Required. The unit of measure Limit is
	// expressed in."
	ChargingRateUnit ChargingRateUnitType
	// ChargingSchedulePeriod is chargingSchedulePeriod,
	// ChargingSchedulePeriod, 1..*. Spec: "Required. List of
	// ChargingSchedulePeriod elements defining maximum power or current
	// usage over time. The startPeriod of the first ChargingSchedulePeriod
	// SHALL always be 0." (section 7.13, errata v4.0 item 4.17)
	ChargingSchedulePeriod []ChargingSchedulePeriod
	// MinChargingRate is minChargingRate, decimal, 0..1. Spec: "Optional.
	// Minimum charging rate supported by the electric vehicle. The unit of
	// measure is defined by the chargingRateUnit. [...] Accepts at most one
	// digit fraction (e.g. 8.1)" The spec states no minimum value.
	//
	// Build it from the wire text with [NewDecimal], which keeps every digit
	// that was sent, so the rule is checked on the exact value.
	MinChargingRate *Decimal
}

// ChargingSchedule is the OCPP 1.6 class ChargingSchedule: "Charging
// schedule structure defines a list of charging periods, as used in:
// GetCompositeSchedule.conf and ChargingProfile."
//
// Fields: duration (integer, 0..1), startSchedule (dateTime, 0..1),
// chargingRateUnit ([ChargingRateUnitType], 1..1), chargingSchedulePeriod
// ([ChargingSchedulePeriod], 1..*) and minChargingRate (decimal, 0..1).
//
// Errata v4.0 item 3.57 adds to startSchedule: "When ChargingSchedule is
// used as part of a GetCompositeSchedule.conf message, then this field must
// be omitted." That rule depends on the message, so this type does not
// check it.
//
// ChargingSchedule holds a list (chargingSchedulePeriod), so == does not
// compile for it. To compare two values, compare the accessors one by one.
//
// Spec: OCPP 1.6 Edition 2, section 7.13 ChargingSchedule, with errata
// v4.0 items 3.57 and 4.17.
type ChargingSchedule struct {
	duration               *Integer
	startSchedule          *DateTime
	chargingRateUnit       ChargingRateUnitType
	chargingSchedulePeriod []ChargingSchedulePeriod
	minChargingRate        *Decimal
}

// NewChargingSchedule creates a new [ChargingSchedule] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue] unless the
// rule says otherwise. The rules of section 7.13:
//   - ChargingRateUnit is "Required" and is a [ChargingRateUnitType] value,
//     "W" or "A" (sections 7.13 and 7.12). An empty unit wraps
//     [ErrEmptyValue].
//   - [ChargingSchedulePeriod] has at least one entry, because its
//     cardinality is 1..* (section 7.13). An empty list wraps
//     ErrEmptyValue.
//   - The StartPeriod of the first period is 0. Section 7.13, as corrected
//     by errata v4.0 item 4.17: "The startPeriod of the first
//     ChargingSchedulePeriod SHALL always be 0."
//   - MinChargingRate, when set, has at most one fraction digit. Section
//     7.13: "Accepts at most one digit fraction (e.g. 8.1)"
//
// OCPP 1.6 section 7.13 defines minChargingRate as a decimal and states no
// minimum value, so a negative minChargingRate is accepted.
//
// Not checked, because section 7.13 states no rule for them:
//   - The order of the periods after the first. The spec does not say that
//     startPeriod increases, so the periods are not compared.
//   - A negative duration. Duration is an integer with no stated minimum.
//
// The rule that the list has at least one period comes from the
// cardinality 1..* in the table of section 7.13. The official OCPP 1.6
// JSON schemas have no minItems for chargingSchedulePeriod.
//
// Size: section 7.13 states no maximum number of periods, so
// NewChargingSchedule accepts a list of any length, and its time and memory
// grow with the length of the list. The configuration key
// ChargingScheduleMaxPeriods (section 9.4.3) gives the "Maximum number of
// periods that may be defined per ChargingSchedule." That limit is a Charge
// Point setting, not a rule of the type, so NewChargingSchedule does not
// check it. Limit the size of untrusted input before you build the periods,
// for example in the transport layer.
func NewChargingSchedule(
	fields ChargingScheduleFields,
) (ChargingSchedule, error) {
	errs := checkChargingSchedule(fields)
	if len(errs) > errCountZero {
		return ChargingSchedule{}, errors.Join(errs...)
	}

	return copyChargingSchedule(fields), nil
}

// checkChargingSchedule checks the rules of section 7.13 on fields.
//
// OCPP 1.6 section 7.13 (with errata v4.0 4.17) says: "The startPeriod of
// the first ChargingSchedulePeriod SHALL always be 0." The spec states no
// order for the later periods, so they are not checked against each other.
func checkChargingSchedule(fields ChargingScheduleFields) []error {
	var errs []error

	err := requiredEnum(
		"chargingRateUnit",
		"ChargingRateUnitType",
		fields.ChargingRateUnit,
		chargingRateUnitRule,
		chargingScheduleSection,
		"7.12",
	)
	if err != nil {
		errs = append(errs, err)
	}

	periods := fields.ChargingSchedulePeriod

	switch {
	case len(periods) == periodsLenZero:
		errs = append(errs, emptyValue(
			"chargingSchedulePeriod",
			"ChargingSchedulePeriod",
			schedulePeriodRequiredRule,
			chargingScheduleSection,
		))
	case periods[firstPeriodIndex].StartPeriod().Value() != firstStartPeriod:
		errs = append(errs, invalidValue(
			"chargingSchedulePeriod[0].startPeriod",
			integerType,
			periods[firstPeriodIndex].StartPeriod().String(),
			firstStartPeriodRule,
			chargingScheduleSection,
		))
	default:
		// The list has a first period that starts at 0.
	}

	if fields.MinChargingRate != nil {
		err := checkChargingRate(
			*fields.MinChargingRate,
			chargingScheduleSection,
		)
		if err != nil {
			errs = append(errs, inField("minChargingRate", err))
		}
	}

	return errs
}

// copyChargingSchedule copies checked fields into a [ChargingSchedule].
func copyChargingSchedule(fields ChargingScheduleFields) ChargingSchedule {
	return ChargingSchedule{
		duration:               copyPointer(fields.Duration),
		startSchedule:          copyPointer(fields.StartSchedule),
		chargingRateUnit:       fields.ChargingRateUnit,
		chargingSchedulePeriod: slices.Clone(fields.ChargingSchedulePeriod),
		minChargingRate:        copyPointer(fields.MinChargingRate),
	}
}

// Duration returns a copy of duration (section 7.13), or nil if the field
// is absent:
// "Duration of the charging schedule in seconds."
func (c ChargingSchedule) Duration() *Integer {
	if c.duration == nil {
		return nil
	}

	copiedDuration := *c.duration

	return &copiedDuration
}

// StartSchedule returns a copy of startSchedule (section 7.13), or nil if
// the field is absent: "Starting point of an absolute schedule. If absent the
// schedule will be relative to start of charging."
func (c ChargingSchedule) StartSchedule() *DateTime {
	if c.startSchedule == nil {
		return nil
	}

	copiedStartSchedule := *c.startSchedule

	return &copiedStartSchedule
}

// ChargingRateUnit returns chargingRateUnit (section 7.13): "The unit of
// measure Limit is expressed in." Section 7.12 defines its values.
func (c ChargingSchedule) ChargingRateUnit() ChargingRateUnitType {
	return c.chargingRateUnit
}

// ChargingSchedulePeriod returns a copy of chargingSchedulePeriod
// (section 7.13): "List of ChargingSchedulePeriod elements defining maximum
// power or current usage over time."
//
// Each call allocates and copies the whole list, so one call costs time and
// memory in proportion to the number of periods. Call it once and keep the
// result. Do not call it for each index in a loop: that costs time in
// proportion to the square of the number of periods. The copy keeps the
// [ChargingSchedule] immutable: a change to the returned slice does not
// change the ChargingSchedule.
func (c ChargingSchedule) ChargingSchedulePeriod() []ChargingSchedulePeriod {
	if c.chargingSchedulePeriod == nil {
		return nil
	}

	copiedPeriods := make(
		[]ChargingSchedulePeriod,
		len(c.chargingSchedulePeriod),
	)
	copy(copiedPeriods, c.chargingSchedulePeriod)

	return copiedPeriods
}

// MinChargingRate returns a copy of minChargingRate (section 7.13), or nil
// if the field is absent: "Minimum charging rate supported by the electric
// vehicle." It has at most one fraction digit.
func (c ChargingSchedule) MinChargingRate() *Decimal {
	if c.minChargingRate == nil {
		return nil
	}

	copiedRate := *c.minChargingRate

	return &copiedRate
}

// String returns a text form of the [ChargingSchedule] for debugging. It lists
// each field that is set, in spec order, under its spec field name.
// Lists show only their length. For example:
//
//	ChargingSchedule{chargingRateUnit: W, chargingSchedulePeriod: [1 item]}
//
// The format may change between releases; do not parse it.
func (c ChargingSchedule) String() string {
	result := "ChargingSchedule{"
	separator := ""

	if c.duration != nil {
		result += "duration: " + c.duration.String()
		separator = ", "
	}

	if c.startSchedule != nil {
		result += separator + "startSchedule: " + c.startSchedule.String()
		separator = ", "
	}

	result += separator + "chargingRateUnit: " + c.chargingRateUnit.String()
	result += ", chargingSchedulePeriod: [" +
		itemCount(len(c.chargingSchedulePeriod)) + "]"

	if c.minChargingRate != nil {
		result += ", minChargingRate: " + c.minChargingRate.String()
	}

	result += "}"

	return result
}

// validate reports whether the [ChargingSchedule] meets the rules of
// section 7.13. It returns nil for every value from [NewChargingSchedule].
//
// The zero value ChargingSchedule{} does not pass. validate returns an
// error that joins one [*ValidationError] for each rule that fails:
//   - chargingRateUnit is "Required" (section 7.13). An empty unit wraps
//     [ErrEmptyValue].
//   - chargingSchedulePeriod has at least one entry, because its
//     cardinality is 1..* (section 7.13). An empty list wraps
//     ErrEmptyValue.
//
// A constructor that takes a ChargingSchedule calls validate to reject the
// zero value. validate never panics.
func (c ChargingSchedule) validate() error {
	var errs []error

	err := requiredEnum(
		"chargingRateUnit",
		"ChargingRateUnitType",
		c.chargingRateUnit,
		chargingRateUnitRule,
		chargingScheduleSection,
		"7.12",
	)
	if err != nil {
		errs = append(errs, err)
	}

	if len(c.chargingSchedulePeriod) == periodsLenZero {
		errs = append(errs, emptyValue(
			"chargingSchedulePeriod",
			"ChargingSchedulePeriod",
			schedulePeriodRequiredRule,
			chargingScheduleSection,
		))
	}

	return errors.Join(errs...)
}
