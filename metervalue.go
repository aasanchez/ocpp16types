package ocpp16types

import (
	"errors"
	"fmt"
	"strconv"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*MeterValue)(nil)

const (
	// sampledValuesLenZero is the empty sampledValue list length.
	sampledValuesLenZero = 0
	// sampledValueRequiredRule is the Rule of the *ValidationError for a
	// MeterValue without sampledValue (section 7.33).
	sampledValueRequiredRule = "Required. One or more measured values " +
		"(cardinality 1..*)"
)

// MeterValueInput holds the raw fields of a MeterValue (section 7.33).
// NewMeterValue validates them.
type MeterValueInput struct {
	// Timestamp is timestamp, dateTime, 1..1, as an RFC 3339 string
	// (section 3.15). Spec: "Required. Timestamp for measured value(s)."
	Timestamp string
	// SampledValue is sampledValue, SampledValue, 1..*. Spec: "Required.
	// One or more measured values"
	SampledValue []SampledValueInput
}

// MeterValue is the OCPP 1.6 class MeterValue: "Collection of one or more
// sampled values in MeterValues.req and StopTransaction.req. All sampled
// values in a MeterValue are sampled at the same point in time."
//
// Fields: timestamp (dateTime, 1..1) and sampledValue (SampledValue, 1..*).
//
// Spec: OCPP 1.6 Edition 2, section 7.33 MeterValue.
type MeterValue struct {
	timestamp    DateTime
	sampledValue []SampledValue
}

// Timestamp returns timestamp (section 7.33). Spec: "Timestamp for measured
// value(s)."
func (m MeterValue) Timestamp() DateTime {
	return m.timestamp
}

// SampledValue returns a copy of sampledValue (section 7.33): "One or more
// measured values".
//
// Each call allocates and copies the whole list, so one call costs time and
// memory in proportion to the number of sampled values. Call it once and
// keep the result. Do not call it for each index in a loop: that costs time
// in proportion to the square of the number of sampled values. The copy
// keeps the MeterValue immutable: a change to the returned slice does not
// change the MeterValue.
func (m MeterValue) SampledValue() []SampledValue {
	if m.sampledValue == nil {
		return nil
	}

	copiedValues := make([]SampledValue, len(m.sampledValue))
	copy(copiedValues, m.sampledValue)

	return copiedValues
}

// validate reports whether the MeterValue meets the rules of section 7.33.
// It returns nil for every value from NewMeterValue.
//
// The zero value MeterValue{} does not pass: it has no sampledValue, and
// the cardinality of sampledValue is 1..* (section 7.33). For the zero
// value, validate returns a *ValidationError for sampledValue that wraps
// ErrEmptyValue. A constructor that takes a MeterValue calls validate to
// reject the zero value. validate never panics.
//
// The timestamp of the zero value is 0001-01-01T00:00:00Z. That is a valid
// dateTime (section 3.15), so validate does not report it.
func (m MeterValue) validate() error {
	if len(m.sampledValue) == sampledValuesLenZero {
		return emptyValue(
			"sampledValue",
			"SampledValue",
			sampledValueRequiredRule,
			"7.33",
		)
	}

	return nil
}

// String implements the fmt.Stringer interface, returning a human-readable
// representation of the MeterValue for debugging purposes.
func (m MeterValue) String() string {
	result := "MeterValue{Timestamp: " + m.timestamp.String()

	result += fmt.Sprintf(", SampledValue: [%d items]", len(m.sampledValue))

	result += "}"

	return result
}

// NewMeterValue creates a new MeterValue from the given input.
//
// It checks every field and returns an error that joins one
// *ValidationError for each rule that fails (see ValidationErrors). Each
// one wraps ErrInvalidValue unless stated otherwise. The rules:
//   - Timestamp is a valid dateTime (sections 7.33 and 3.15). An empty
//     Timestamp wraps ErrEmptyValue; an invalid one wraps ErrInvalidValue.
//   - SampledValue has at least one entry, because its cardinality is 1..*
//     (section 7.33). An empty list wraps ErrEmptyValue.
//   - Each entry is a valid SampledValue (section 7.43); see
//     NewSampledValue.
//
// Size: section 7.33 states no maximum number of sampled values, so
// NewMeterValue accepts a list of any length. It checks every entry and
// reports one *ValidationError for each rule that fails, so time, memory
// and the number of errors grow with the length of the list. Limit the
// size of untrusted input before you call NewMeterValue, for example in the
// transport layer.
func NewMeterValue(input MeterValueInput) (MeterValue, error) {
	var errs []error

	timestamp, err := NewDateTime(input.Timestamp)
	if err != nil {
		errs = append(errs, inField("timestamp", err))
	}

	sampledValues, sampledValueErrs := validateMeterValueSampledValues(
		input.SampledValue,
	)
	errs = append(errs, sampledValueErrs...)

	if len(errs) > errCountZero {
		return MeterValue{}, errors.Join(errs...)
	}

	return MeterValue{
		timestamp:    timestamp,
		sampledValue: sampledValues,
	}, nil
}

// validateMeterValueSampledValues validates sampledValue (section 7.33):
// the list has at least one entry, and each entry is a valid SampledValue
// (section 7.43).
func validateMeterValueSampledValues(
	sampledValues []SampledValueInput,
) ([]SampledValue, []error) {
	if len(sampledValues) == sampledValuesLenZero {
		return nil, []error{
			emptyValue(
				"sampledValue",
				"SampledValue",
				sampledValueRequiredRule,
				"7.33",
			),
		}
	}

	var errs []error

	var validValues []SampledValue

	for i, svInput := range sampledValues {
		sampledValue, err := NewSampledValue(svInput)
		if err != nil {
			errs = append(
				errs,
				inField("sampledValue["+strconv.Itoa(i)+"]", err),
			)

			continue
		}

		validValues = append(validValues, sampledValue)
	}

	return validValues, errs
}
