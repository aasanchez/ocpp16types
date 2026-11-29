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

// ChargingSchedulePeriodInput represents the raw input data for creating a
// ChargingSchedulePeriod. The constructor NewChargingSchedulePeriod validates
// all fields automatically.
type ChargingSchedulePeriodInput struct {
	// Required: Start of the period relative to schedule start (seconds)
	StartPeriod int
	// Required: Charging rate limit during the schedule period, in the
	// applicable chargingRateUnit, for example in Amperes or Watts
	// (OCPP 1.6 section 7.14). The spec states no minimum value. Accepts at
	// most one digit fraction (e.g. 8.1).
	Limit float64
	// Optional. The number of phases that can be used for charging. If a
	// number of phases is needed, numberPhases=3 will be assumed unless
	// another number is given (OCPP 1.6 section 7.14). The spec states no
	// range for this field, so any value that is a valid Integer is
	// accepted. Use nil when the field is absent.
	NumberPhases *int
}

// ChargingSchedulePeriod represents a period within a charging schedule
// as defined in OCPP 1.6.
type ChargingSchedulePeriod struct {
	startPeriod  Integer
	limit        Decimal
	numberPhases *Integer
}

// NewChargingSchedulePeriod creates a new ChargingSchedulePeriod from input.
// It checks every field and returns an error that joins one
// *ValidationError for each rule that fails (see ValidationErrors):
//   - StartPeriod is outside the Integer range (-2147483648 to 2147483647)
//   - Limit is NaN or infinite
//   - Limit has more than one fraction digit (section 7.14: "Accepts at
//     most one digit fraction (e.g. 8.1)")
//   - NumberPhases (if provided) is not a valid Integer (see NewInteger)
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
// minChargingRate (7.13), to a Decimal. Both fields "Accept at most one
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

// StartPeriod returns the start period in seconds relative to schedule start.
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
// needed, numberPhases=3 will be assumed (OCPP 1.6 sections 7.13 and 7.14).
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
