package ocpp16types

import (
	"errors"
	"fmt"
	"strconv"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingSchedule)(nil)

const (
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
		"ChargingSchedulePeriod SHALL always be 0 (errata v4.0 4.17)"
	// chargingRateUnitRule is the Rule of the *ValidationError for a
	// ChargingSchedule without chargingRateUnit (section 7.13).
	chargingRateUnitRule = "Required. The unit of measure Limit is " +
		"expressed in."
	// schedulePeriodRequiredRule is the Rule of the *ValidationError for a
	// ChargingSchedule without chargingSchedulePeriod (section 7.13).
	schedulePeriodRequiredRule = "Required. List of ChargingSchedulePeriod " +
		"elements (cardinality 1..*)"
)

// ChargingScheduleInput holds the raw fields of a ChargingSchedule
// (section 7.13). NewChargingSchedule validates them.
type ChargingScheduleInput struct {
	// Duration is duration, integer, 0..1. Spec: "Optional. Duration of the
	// charging schedule in seconds. If the duration is left empty, the last
	// period will continue indefinitely or until end of the transaction in
	// case startSchedule is absent."
	Duration *int
	// ChargingRateUnit is chargingRateUnit, ChargingRateUnitType, 1..1.
	// Spec: "Required. The unit of measure Limit is expressed in." Must be
	// "W" or "A" (section 7.12).
	ChargingRateUnit string
	// ChargingSchedulePeriod is chargingSchedulePeriod,
	// ChargingSchedulePeriod, 1..*. Spec: "Required. List of
	// ChargingSchedulePeriod elements defining maximum power or current
	// usage over time. The startPeriod of the first ChargingSchedulePeriod
	// SHALL always be 0." (section 7.13, errata v4.0 item 4.17)
	ChargingSchedulePeriod []ChargingSchedulePeriodInput
	// MinChargingRate is minChargingRate, decimal, 0..1. Spec: "Optional.
	// Minimum charging rate supported by the electric vehicle. The unit of
	// measure is defined by the chargingRateUnit. [...] Accepts at most one
	// digit fraction (e.g. 8.1)" The spec states no minimum value.
	MinChargingRate *float64
	// StartSchedule is startSchedule, dateTime, 0..1, as an RFC 3339
	// string (section 3.15). Spec: "Optional. Starting point of an absolute
	// schedule. If absent the schedule will be relative to start of
	// charging."
	StartSchedule *string
}

// ChargingSchedule is the OCPP 1.6 class ChargingSchedule: "Charging
// schedule structure defines a list of charging periods, as used in:
// GetCompositeSchedule.conf and ChargingProfile."
//
// Fields: duration (integer, 0..1), startSchedule (dateTime, 0..1),
// chargingRateUnit (ChargingRateUnitType, 1..1), chargingSchedulePeriod
// (ChargingSchedulePeriod, 1..*) and minChargingRate (decimal, 0..1).
//
// Errata v4.0 item 3.57 adds to startSchedule: "When ChargingSchedule is
// used as part of a GetCompositeSchedule.conf message, then this field must
// be omitted." That rule depends on the message, so this type does not
// check it.
//
// Spec: OCPP 1.6 Edition 2, section 7.13 ChargingSchedule.
type ChargingSchedule struct {
	duration               *Integer
	startSchedule          *DateTime
	chargingRateUnit       ChargingRateUnitType
	chargingSchedulePeriod []ChargingSchedulePeriod
	minChargingRate        *Decimal
}

// NewChargingSchedule creates a new ChargingSchedule from input.
//
// It checks every field and returns an error that joins one
// *ValidationError for each rule that fails (see ValidationErrors). Each
// one wraps ErrInvalidValue unless stated otherwise. The rules:
//   - Duration, when set, is an integer (section 7.13): it must fit the
//     Integer range (-2147483648 to 2147483647).
//   - ChargingRateUnit is a ChargingRateUnitType value, "W" or "A"
//     (sections 7.13 and 7.12).
//   - ChargingSchedulePeriod has at least one entry, because its
//     cardinality is 1..* (section 7.13). An empty list wraps
//     ErrEmptyValue.
//   - Each period is a valid ChargingSchedulePeriod (section 7.14); see
//     NewChargingSchedulePeriod.
//   - The StartPeriod of the first period is 0. Section 7.13, as corrected
//     by errata v4.0 item 4.17: "The startPeriod of the first
//     ChargingSchedulePeriod SHALL always be 0."
//   - MinChargingRate, when set, is a decimal with at most one fraction
//     digit. Section 7.13: "Accepts at most one digit fraction (e.g.
//     8.1)." NaN and infinite values fail.
//   - StartSchedule, when set, is a valid dateTime (section 3.15).
//
// OCPP 1.6 section 7.13 defines minChargingRate as a decimal and states no
// minimum value, so a negative minChargingRate is accepted. NaN and infinite
// values are rejected because they are not decimal numbers.
//
// Size: section 7.13 states no maximum number of periods, so
// NewChargingSchedule accepts a list of any length. It checks every period
// and reports one *ValidationError for each rule that fails, so time,
// memory and the number of errors grow with the length of the list. The
// configuration key ChargingScheduleMaxPeriods (section 9.4.3) gives the
// "Maximum number of periods that may be defined per ChargingSchedule."
// That limit is a Charge Point setting, not a rule of the type, so
// NewChargingSchedule does not check it. Limit the size of untrusted input
// before you call NewChargingSchedule, for example in the transport layer.
func NewChargingSchedule(
	input ChargingScheduleInput,
) (ChargingSchedule, error) {
	var errs []error

	var duration *Integer

	if input.Duration != nil {
		d, err := NewInteger(*input.Duration)
		if err != nil {
			errs = append(errs, inField("duration", err))
		} else {
			duration = &d
		}
	}

	var startSchedule *DateTime

	if input.StartSchedule != nil {
		ss, err := NewDateTime(*input.StartSchedule)
		if err != nil {
			errs = append(errs, inField("startSchedule", err))
		} else {
			startSchedule = &ss
		}
	}

	chargingRateUnit, err := validateChargingRateUnit(input.ChargingRateUnit)
	if err != nil {
		errs = append(errs, err)
	}

	periods, periodErrs := validateSchedulePeriods(input.ChargingSchedulePeriod)
	errs = append(errs, periodErrs...)

	var minChargingRate *Decimal

	if input.MinChargingRate != nil {
		rate, err := newChargingRate(*input.MinChargingRate, "7.13")
		if err != nil {
			errs = append(errs, inField("minChargingRate", err))
		} else {
			minChargingRate = &rate
		}
	}

	if len(errs) > errCountZero {
		return ChargingSchedule{}, errors.Join(errs...)
	}

	return ChargingSchedule{
		duration:               duration,
		startSchedule:          startSchedule,
		chargingRateUnit:       chargingRateUnit,
		chargingSchedulePeriod: periods,
		minChargingRate:        minChargingRate,
	}, nil
}

// validateChargingRateUnit validates the charging rate unit field.
func validateChargingRateUnit(unit string) (ChargingRateUnitType, error) {
	chargingRateUnit := ChargingRateUnitType(unit)
	if !chargingRateUnit.IsValid() {
		return "", invalidEnum(
			"chargingRateUnit",
			"ChargingRateUnitType",
			unit,
			"7.12",
		)
	}

	return chargingRateUnit, nil
}

// validateSchedulePeriods validates the charging schedule periods.
//
// OCPP 1.6 section 7.13 (with errata v4.0 4.17) says: "The startPeriod of
// the first ChargingSchedulePeriod SHALL always be 0." The spec states no
// order for the later periods, so they are not checked against each other.
func validateSchedulePeriods(
	periods []ChargingSchedulePeriodInput,
) ([]ChargingSchedulePeriod, []error) {
	if len(periods) == periodsLenZero {
		return nil, []error{
			emptyValue(
				"chargingSchedulePeriod",
				"ChargingSchedulePeriod",
				schedulePeriodRequiredRule,
				"7.13",
			),
		}
	}

	var errs []error

	var validPeriods []ChargingSchedulePeriod

	for i, periodInput := range periods {
		period, err := NewChargingSchedulePeriod(periodInput)
		if err != nil {
			errs = append(
				errs,
				inField("chargingSchedulePeriod["+strconv.Itoa(i)+"]", err),
			)

			continue
		}

		if i == firstPeriodIndex &&
			period.StartPeriod().Value() != firstStartPeriod {
			errs = append(errs, invalidValue(
				"chargingSchedulePeriod["+strconv.Itoa(i)+"].startPeriod",
				integerType,
				period.StartPeriod().String(),
				firstStartPeriodRule,
				"7.13",
			))

			continue
		}

		validPeriods = append(validPeriods, period)
	}

	return validPeriods, errs
}

// validate reports whether the ChargingSchedule meets the rules of
// section 7.13. It returns nil for every value from NewChargingSchedule.
//
// The zero value ChargingSchedule{} does not pass. validate returns an
// error that joins one *ValidationError for each rule that fails:
//   - chargingRateUnit is "Required" (section 7.13). An empty unit wraps
//     ErrEmptyValue.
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
		"7.13",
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
			"7.13",
		))
	}

	return errors.Join(errs...)
}

// Duration returns duration (section 7.13), or nil if the field is absent:
// "Duration of the charging schedule in seconds."
func (c ChargingSchedule) Duration() *Integer {
	if c.duration == nil {
		return nil
	}

	copiedDuration := *c.duration

	return &copiedDuration
}

// StartSchedule returns startSchedule (section 7.13), or nil if the field
// is absent: "Starting point of an absolute schedule. If absent the
// schedule will be relative to start of charging."
func (c ChargingSchedule) StartSchedule() *DateTime {
	if c.startSchedule == nil {
		return nil
	}

	copiedStartSchedule := *c.startSchedule

	return &copiedStartSchedule
}

// ChargingRateUnit returns the unit of measure in which limits are
// expressed, as a ChargingRateUnitType (OCPP 1.6 Edition 2, section 7.12).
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
// ChargingSchedule immutable: a change to the returned slice does not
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

// MinChargingRate returns the minimum charging rate supported by the electric
// vehicle, in the chargingRateUnit (OCPP 1.6 section 7.13), or nil if not
// specified. It has at most one fraction digit.
func (c ChargingSchedule) MinChargingRate() *Decimal {
	if c.minChargingRate == nil {
		return nil
	}

	copiedRate := *c.minChargingRate

	return &copiedRate
}

// String implements the fmt.Stringer interface, returning a human-readable
// representation of the ChargingSchedule for debugging purposes.
func (c ChargingSchedule) String() string {
	result := "ChargingSchedule{RateUnit: " + c.chargingRateUnit.String()

	result += fmt.Sprintf(
		", Periods: [%d items]",
		len(c.chargingSchedulePeriod),
	)

	if c.duration != nil {
		result += ", Duration: " + c.duration.String()
	}

	if c.startSchedule != nil {
		result += ", StartSchedule: " + c.startSchedule.String()
	}

	if c.minChargingRate != nil {
		result += ", MinChargingRate: " + c.minChargingRate.String()
	}

	result += "}"

	return result
}
