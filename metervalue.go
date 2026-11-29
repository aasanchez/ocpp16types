package ocpp16types

import (
	"errors"
	"fmt"
	"strconv"
	"time"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*MeterValue)(nil)

const (
	// meterValueErrCountZero is the empty error count.
	meterValueErrCountZero = 0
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

// String implements the fmt.Stringer interface, returning a human-readable
// representation of the MeterValue for debugging purposes.
func (m MeterValue) String() string {
	result := "MeterValue{Timestamp: " + m.timestamp.String()

	result += fmt.Sprintf(", SampledValue: [%d items]", len(m.sampledValue))

	result += "}"

	return result
}

// meterValueValidation holds validated fields during construction.
type meterValueValidation struct {
	timestamp    DateTime
	sampledValue []SampledValue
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
	validated, errs := validateMeterValueInput(input)
	if errs != nil {
		return MeterValue{}, errors.Join(errs...)
	}

	return MeterValue(validated), nil
}

func validateMeterValueInput(
	input MeterValueInput,
) (meterValueValidation, []error) {
	var errs []error

	var validated meterValueValidation

	validated.timestamp, errs = validateMeterValueTimestamp(
		input.Timestamp,
		errs,
	)
	validated.sampledValue, errs = validateMeterValueSampledValues(
		input.SampledValue,
		errs,
	)

	return validated, errs
}

func validateMeterValueTimestamp(
	timestamp string,
	errs []error,
) (DateTime, []error) {
	dateTime, err := NewDateTime(timestamp)
	if err != nil {
		return DateTime{value: time.Time{}}, append(
			errs,
			inField("timestamp", err),
		)
	}

	return dateTime, errs
}

func validateMeterValueSampledValues(
	sampledValues []SampledValueInput,
	errs []error,
) ([]SampledValue, []error) {
	if len(sampledValues) == meterValueErrCountZero {
		return nil, append(
			errs,
			emptyValue(
				"sampledValue",
				"SampledValue",
				"Required. One or more measured values (cardinality 1..*)",
				"7.33",
			),
		)
	}

	var validValues []SampledValue

	for i, svInput := range sampledValues {
		sampledValue, err := NewSampledValue(svInput)
		if err != nil {
			errs = append(
				errs,
				inField("sampledValue["+strconv.Itoa(i)+"]", err),
			)
		} else {
			validValues = append(validValues, sampledValue)
		}
	}

	return validValues, errs
}
