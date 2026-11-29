package ocpp16types

import (
	"fmt"
	"math"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingSchedulePeriod)(nil)

const (
	// limitZero is the minimum valid limit value.
	limitZero = 0
)

// ChargingSchedulePeriodInput represents the raw input data for creating a
// ChargingSchedulePeriod. The constructor NewChargingSchedulePeriod validates
// all fields automatically.
type ChargingSchedulePeriodInput struct {
	// Required: Start of the period relative to schedule start (seconds)
	StartPeriod int
	// Required: Power limit during the schedule period (W or A depending on
	// chargingRateUnit)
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
	limit        float64
	numberPhases *Integer
}

// NewChargingSchedulePeriod creates a new ChargingSchedulePeriod from input.
// Returns an error if:
//   - StartPeriod is negative or exceeds 2147483647
//   - Limit is negative, NaN or infinite
//   - NumberPhases (if provided) is not a valid Integer (see NewInteger)
//
// OCPP 1.6 section 7.14 gives numberPhases no range, so this constructor
// does not limit it to 1 to 3.
func NewChargingSchedulePeriod(
	input ChargingSchedulePeriodInput,
) (ChargingSchedulePeriod, error) {
	startPeriod, err := NewInteger(input.StartPeriod)
	if err != nil {
		return ChargingSchedulePeriod{}, fmt.Errorf("startPeriod: %w", err)
	}

	if !isFiniteNonNegative(input.Limit) {
		return ChargingSchedulePeriod{}, fmt.Errorf(
			"limit: %w",
			ErrInvalidValue,
		)
	}

	var numberPhases *Integer

	if input.NumberPhases != nil {
		np, err := NewInteger(*input.NumberPhases)
		if err != nil {
			return ChargingSchedulePeriod{}, fmt.Errorf("numberPhases: %w", err)
		}

		numberPhases = &np
	}

	return ChargingSchedulePeriod{
		startPeriod:  startPeriod,
		limit:        input.Limit,
		numberPhases: numberPhases,
	}, nil
}

// isFiniteNonNegative reports whether value is a finite number of zero or
// more. It returns false for NaN and for positive or negative infinity.
func isFiniteNonNegative(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && value >= limitZero
}

// StartPeriod returns the start period in seconds relative to schedule start.
func (c ChargingSchedulePeriod) StartPeriod() Integer {
	return c.startPeriod
}

// Limit returns the power limit during this period.
func (c ChargingSchedulePeriod) Limit() float64 {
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

	result += fmt.Sprintf(", Limit: %g", c.limit)

	if c.numberPhases != nil {
		result += ", NumberPhases: " + c.numberPhases.String()
	}

	result += "}"

	return result
}
