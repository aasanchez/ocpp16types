package ocpp16types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingSchedulePeriod)(nil)

const (
	// maxRateFractionDigits is the largest number of fraction digits that
	// limit (7.14) and minChargingRate (7.13) accept.
	maxRateFractionDigits = 1
)

// ChargingSchedulePeriodInput holds the raw fields of a
// ChargingSchedulePeriod (section 7.14). NewChargingSchedulePeriod validates
// them.
type ChargingSchedulePeriodInput struct {
	// StartPeriod is startPeriod, integer, 1..1. Spec: "Required. Start of
	// the period, in seconds from the start of schedule. The value of
	// StartPeriod also defines the stop time of the previous period."
	StartPeriod int
	// Limit is limit, decimal, 1..1. Spec: "Required. Charging rate limit
	// during the schedule period, in the applicable chargingRateUnit, for
	// example in Amperes or Watts. Accepts at most one digit fraction (e.g.
	// 8.1)." The spec states no minimum value.
	Limit float64
	// NumberPhases is numberPhases, integer, 0..1. Spec: "Optional. The
	// number of phases that can be used for charging. If a number of phases
	// is needed, numberPhases=3 will be assumed unless another number is
	// given." The spec states no range for this field, so any value that is
	// a valid Integer is accepted. Use nil when the field is absent.
	NumberPhases *int
}

// ChargingSchedulePeriod is the OCPP 1.6 class ChargingSchedulePeriod:
// "Charging schedule period structure defines a time period in a charging
// schedule, as used in: ChargingSchedule."
//
// Fields: startPeriod (integer, 1..1), limit (decimal, 1..1) and
// numberPhases (integer, 0..1).
//
// Spec: OCPP 1.6 Edition 2, section 7.14 ChargingSchedulePeriod.
type ChargingSchedulePeriod struct {
	startPeriod  Integer
	limit        Decimal
	numberPhases *Integer
}

// NewChargingSchedulePeriod creates a new ChargingSchedulePeriod from input.
//
// It checks every field and returns an error that joins one
// *ValidationError for each rule that fails (see ValidationErrors). Each
// one wraps ErrInvalidValue unless stated otherwise. The rules:
//   - StartPeriod is an integer (section 7.14): it must fit the Integer
//     range (-2147483648 to 2147483647).
//   - Limit is a decimal (section 7.14): NaN and infinite values fail.
//   - Limit has at most one fraction digit. Section 7.14: "Accepts at most
//     one digit fraction (e.g. 8.1)."
//   - NumberPhases, when set, is an integer (section 7.14): it must fit the
//     Integer range.
//
// OCPP 1.6 section 7.14 defines limit as a decimal and states no minimum
// value, so a negative limit is accepted. NaN and infinite values are
// rejected because they are not decimal numbers. Section 7.14 gives
// numberPhases no range, so this constructor does not limit it to 1 to 3.
func NewChargingSchedulePeriod(
	input ChargingSchedulePeriodInput,
) (ChargingSchedulePeriod, error) {
	var errs []error

	startPeriod, err := NewInteger(input.StartPeriod)
	if err != nil {
		errs = append(errs, inField("startPeriod", err))
	}

	limit, err := newChargingRate(input.Limit, "7.14")
	if err != nil {
		errs = append(errs, inField("limit", err))
	}

	var numberPhases *Integer

	if input.NumberPhases != nil {
		np, err := NewInteger(*input.NumberPhases)
		if err != nil {
			errs = append(errs, inField("numberPhases", err))
		} else {
			numberPhases = &np
		}
	}

	if len(errs) > errCountZero {
		return ChargingSchedulePeriod{}, errors.Join(errs...)
	}

	return ChargingSchedulePeriod{
		startPeriod:  startPeriod,
		limit:        limit,
		numberPhases: numberPhases,
	}, nil
}

// newChargingRate converts a charging rate, the value of limit (7.14) or
// minChargingRate (7.13), to a Decimal. Both fields "Accepts at most one
// digit fraction (e.g. 8.1)" and state no minimum value. section is the
// section of the field. It returns a *ValidationError that wraps
// ErrInvalidValue if the value is NaN, infinite or has more than one
// fraction digit.
func newChargingRate(value float64, section string) (Decimal, error) {
	rate, err := NewDecimalFromFloat64(value)
	if err != nil {
		return Decimal{}, err
	}

	if rate.FractionDigits() > maxRateFractionDigits {
		return Decimal{}, invalidValue(
			"",
			decimalType,
			rate.String(),
			"Accepts at most one digit fraction (e.g. 8.1)",
			section,
		)
	}

	return rate, nil
}

// StartPeriod returns startPeriod (section 7.14): "Start of the period, in
// seconds from the start of schedule."
func (c ChargingSchedulePeriod) StartPeriod() Integer {
	return c.startPeriod
}

// Limit returns the charging rate limit during this period, in the
// chargingRateUnit of the schedule (OCPP 1.6 section 7.14). It has at most
// one fraction digit.
func (c ChargingSchedulePeriod) Limit() Decimal {
	return c.limit
}

// NumberPhases returns the number of phases that can be used for charging,
// or nil if the field is absent. When it is absent and a number of phases is
// needed, numberPhases=3 will be assumed (OCPP 1.6 sections 7.12 and 7.14).
// This package does not fill in that default.
func (c ChargingSchedulePeriod) NumberPhases() *Integer {
	if c.numberPhases == nil {
		return nil
	}

	copiedNumberPhases := *c.numberPhases

	return &copiedNumberPhases
}

// String implements the fmt.Stringer interface, returning a human-readable
// representation of the ChargingSchedulePeriod for debugging purposes.
func (c ChargingSchedulePeriod) String() string {
	result := "ChargingSchedulePeriod{StartPeriod: " + c.startPeriod.String()

	result += ", Limit: " + c.limit.String()

	if c.numberPhases != nil {
		result += ", NumberPhases: " + c.numberPhases.String()
	}

	result += "}"

	return result
}
