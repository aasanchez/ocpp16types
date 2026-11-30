package ocpp16types

import (
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingSchedulePeriod)(nil)

const (
	// maxRateFractionDigits is the largest number of fraction digits that
	// limit (7.14) and minChargingRate (7.13) accept.
	maxRateFractionDigits = 1
)

// ChargingSchedulePeriodFields holds the validated fields of a
// [ChargingSchedulePeriod] (section 7.14). Build each field with its own
// constructor ([NewInteger], [NewDecimal]); [NewChargingSchedulePeriod] checks
// the rules that section 7.14 adds.
type ChargingSchedulePeriodFields struct {
	// StartPeriod is startPeriod, integer, 1..1. Spec: "Required. Start of
	// the period, in seconds from the start of schedule. The value of
	// StartPeriod also defines the stop time of the previous period."
	StartPeriod Integer
	// Limit is limit, decimal, 1..1. Spec: "Required. Charging rate limit
	// during the schedule period, in the applicable chargingRateUnit, for
	// example in Amperes or Watts. Accepts at most one digit fraction (e.g.
	// 8.1)." The spec states no minimum value.
	//
	// Build it from the wire text with [NewDecimal], which keeps every digit
	// that was sent, so the rule is checked on the exact value.
	Limit Decimal
	// NumberPhases is numberPhases, integer, 0..1. Spec: "Optional. The
	// number of phases that can be used for charging. If a number of phases
	// is needed, numberPhases=3 will be assumed unless another number is
	// given." The spec states no range for this field. Set it to nil to
	// leave the field absent.
	NumberPhases *Integer
}

// ChargingSchedulePeriod is the OCPP 1.6 class ChargingSchedulePeriod:
// "Charging schedule period structure defines a time period in a charging
// schedule, as used in: ChargingSchedule."
//
// Fields: startPeriod (integer, 1..1), limit (decimal, 1..1) and
// numberPhases (integer, 0..1).
//
// Do not compare two ChargingSchedulePeriod values with ==.
// ChargingSchedulePeriod keeps each optional field as a pointer to a private
// copy, so == compares the pointers: two values with the same fields are not
// == when an optional field is set. Compare the accessors one by one instead;
// for an optional field, check for nil first, then compare the values.
//
// Spec: OCPP 1.6 Edition 2, section 7.14 ChargingSchedulePeriod.
type ChargingSchedulePeriod struct {
	startPeriod  Integer
	limit        Decimal
	numberPhases *Integer
}

// NewChargingSchedulePeriod creates a new [ChargingSchedulePeriod] from
// validated fields.
//
// It returns a [*ValidationError] for the field "limit" that wraps
// [ErrInvalidValue] if:
//   - Limit has more than one fraction digit. Section 7.14: "Accepts at
//     most one digit fraction (e.g. 8.1)."
//
// OCPP 1.6 section 7.14 defines limit as a decimal and states no minimum value,
// so a negative limit is accepted. Section 7.14 gives startPeriod the type
// integer and no minimum, so a negative startPeriod is accepted here;
// [NewChargingSchedule] checks that the first one is 0. Section 7.14 gives
// numberPhases no range, so this constructor does not limit it to 1 to 3.
func NewChargingSchedulePeriod(
	fields ChargingSchedulePeriodFields,
) (ChargingSchedulePeriod, error) {
	err := checkChargingRate(fields.Limit, "7.14")
	if err != nil {
		return ChargingSchedulePeriod{}, inField("limit", err)
	}

	return copyChargingSchedulePeriod(fields), nil
}

// copyChargingSchedulePeriod copies checked fields into a
// [ChargingSchedulePeriod].
func copyChargingSchedulePeriod(
	fields ChargingSchedulePeriodFields,
) ChargingSchedulePeriod {
	return ChargingSchedulePeriod{
		startPeriod:  fields.StartPeriod,
		limit:        fields.Limit,
		numberPhases: copyPointer(fields.NumberPhases),
	}
}

// checkChargingRate checks a charging rate, the value of limit (7.14) or
// minChargingRate (7.13). Both fields "Accepts at most one digit fraction
// (e.g. 8.1)" and state no minimum value. section is the section of the
// field. It returns a [*ValidationError] that wraps [ErrInvalidValue] if the
// value has more than one fraction digit. The Rule copies the spec text of
// the field: section 7.14 ends the sentence with a period, section 7.13
// does not.
func checkChargingRate(rate Decimal, section string) error {
	if rate.FractionDigits() > maxRateFractionDigits {
		rule := "Accepts at most one digit fraction (e.g. 8.1)"
		if section == "7.14" {
			rule += "."
		}

		return invalidValue(
			"",
			decimalType,
			rate.String(),
			rule,
			section,
		)
	}

	return nil
}

// StartPeriod returns startPeriod (section 7.14): "Start of the period, in
// seconds from the start of schedule."
func (c ChargingSchedulePeriod) StartPeriod() Integer {
	return c.startPeriod
}

// Limit returns limit (section 7.14): "Charging rate limit during the
// schedule period, in the applicable chargingRateUnit". It has at most one
// fraction digit.
func (c ChargingSchedulePeriod) Limit() Decimal {
	return c.limit
}

// NumberPhases returns a copy of numberPhases (section 7.14), or nil if the
// field is absent: "The number of phases that can be used for charging." If
// a number of phases is needed, "numberPhases=3 will be assumed unless
// another number is given" (sections 7.12 and 7.14). This package does not
// fill in that default.
func (c ChargingSchedulePeriod) NumberPhases() *Integer {
	if c.numberPhases == nil {
		return nil
	}

	copiedNumberPhases := *c.numberPhases

	return &copiedNumberPhases
}

// String returns a text form of the [ChargingSchedulePeriod] for debugging. It
// lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	ChargingSchedulePeriod{startPeriod: 0, limit: 16}
//
// The format may change between releases; do not parse it.
func (c ChargingSchedulePeriod) String() string {
	result := "ChargingSchedulePeriod{startPeriod: " + c.startPeriod.String()
	result += ", limit: " + c.limit.String()

	if c.numberPhases != nil {
		result += ", numberPhases: " + c.numberPhases.String()
	}

	result += "}"

	return result
}
