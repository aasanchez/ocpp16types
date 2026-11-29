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
)

// ChargingScheduleInput represents the raw input data for creating a
// ChargingSchedule. The constructor NewChargingSchedule validates all fields
// automatically.
type ChargingScheduleInput struct {
	// Optional: Duration of the charging schedule in seconds
	Duration *int
	// Required: Unit of measure for charging rate. Must be a
	// ChargingRateUnitType value, "W" or "A" (section 7.12).
	ChargingRateUnit string
	// Required: List of charging schedule periods (at least one). The
	// StartPeriod of the first period SHALL be 0 (section 7.13).
	ChargingSchedulePeriod []ChargingSchedulePeriodInput
	// Optional: Minimum charging rate supported by the electric vehicle, in
	// the chargingRateUnit (OCPP 1.6 section 7.13). The spec states no
	// minimum value. Accepts at most one digit fraction (e.g. 8.1).
	MinChargingRate *float64
	// Optional: Starting point of an absolute schedule (RFC3339 format)
	StartSchedule *string
}

// ChargingSchedule represents a composite charging schedule as defined in
// OCPP 1.6.
type ChargingSchedule struct {
	duration               *Integer
	startSchedule          *DateTime
	chargingRateUnit       ChargingRateUnitType
	chargingSchedulePeriod []ChargingSchedulePeriod
	minChargingRate        *Decimal
}

// NewChargingSchedule creates a new ChargingSchedule from input.
// It checks every field and returns an error that joins one
// *ValidationError for each rule that fails (see ValidationErrors):
//   - Duration (if provided) is outside the Integer range (-2147483648 to
//     2147483647)
//   - ChargingRateUnit is not a valid value ("W" or "A")
//   - ChargingSchedulePeriod is empty or contains invalid periods
//   - The StartPeriod of the first ChargingSchedulePeriod is not 0
//   - MinChargingRate (if provided) is NaN or infinite
//   - MinChargingRate (if provided) has more than one fraction digit
//     (section 7.13: "Accepts at most one digit fraction (e.g. 8.1)")
//   - StartSchedule (if provided) is not a valid RFC3339 timestamp
//
// OCPP 1.6 section 7.13 defines minChargingRate as a decimal and states no
// minimum value, so a negative minChargingRate is accepted. NaN and infinite
// values are rejected because they are not decimal numbers.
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
				"Required. List of ChargingSchedulePeriod elements "+
					"(cardinality 1..*)",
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

// Duration returns the duration in seconds, or nil if not specified.
func (c ChargingSchedule) Duration() *Integer {
	if c.duration == nil {
		return nil
	}

	copiedDuration := *c.duration

	return &copiedDuration
}

// StartSchedule returns the start schedule, or nil if not specified.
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

// ChargingSchedulePeriod returns the list of charging schedule periods.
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
