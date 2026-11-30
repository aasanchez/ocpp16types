package ocpp16types

import (
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*MeterValue)(nil)

const (
	// sampledValuesLenZero is the empty sampledValue list length.
	sampledValuesLenZero = 0
	// sampledValueRequiredRule is the Rule of the *ValidationError for a
	// MeterValue without sampledValue (section 7.33).
	sampledValueRequiredRule = "Required. One or more measured values " +
		"[cardinality 1..*]"
)

// MeterValueFields holds the validated fields of a [MeterValue]
// (section 7.33). Build each field with its own constructor ([NewDateTime],
// [NewSampledValue]); [NewMeterValue] checks the rule that section 7.33 adds.
type MeterValueFields struct {
	// Timestamp is timestamp, dateTime, 1..1. Spec: "Required. Timestamp
	// for measured value(s)."
	//
	// Always set it. The zero DateTime is the valid value
	// 0001-01-01T00:00:00Z, so NewMeterValue cannot tell that Timestamp
	// was not set.
	Timestamp DateTime
	// SampledValue is sampledValue, SampledValue, 1..*. Spec: "Required.
	// One or more measured values"
	SampledValue []SampledValue
}

// MeterValue is the OCPP 1.6 class MeterValue: "Collection of one or more
// sampled values in MeterValues.req and StopTransaction.req. All sampled
// values in a MeterValue are sampled at the same point in time."
//
// Fields: timestamp (dateTime, 1..1) and sampledValue ([SampledValue], 1..*).
//
// MeterValue holds a list (sampledValue), so == does not compile for it. To
// compare two values, compare the accessors one by one.
//
// Spec: OCPP 1.6 Edition 2, section 7.33 MeterValue.
type MeterValue struct {
	timestamp    DateTime
	sampledValue []SampledValue
}

// NewMeterValue creates a new [MeterValue] from validated fields.
//
// It returns a [*ValidationError] for the field "sampledValue" that wraps
// [ErrEmptyValue] if:
//   - [SampledValue] is empty, because its cardinality is 1..*
//     (section 7.33). The rule comes from the cardinality in the table
//     of section 7.33; the official OCPP 1.6 JSON schemas have no minItems
//     for sampledValue.
//
// Not checked: whether Timestamp was set. The zero [DateTime] is the
// valid value 0001-01-01T00:00:00Z, so a MeterValueFields without a
// Timestamp passes with that point in time.
//
// Size: section 7.33 states no maximum number of sampled values, so
// NewMeterValue accepts a list of any length. Limit the size of untrusted
// input before you build the list, for example in the transport layer.
func NewMeterValue(fields MeterValueFields) (MeterValue, error) {
	meterValue := copyMeterValue(fields)

	err := meterValue.validate()
	if err != nil {
		return MeterValue{}, err
	}

	return meterValue, nil
}

// copyMeterValue copies checked fields into a [MeterValue].
func copyMeterValue(fields MeterValueFields) MeterValue {
	return MeterValue{
		timestamp:    fields.Timestamp,
		sampledValue: slices.Clone(fields.SampledValue),
	}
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
// keeps the [MeterValue] immutable: a change to the returned slice does not
// change the MeterValue.
func (m MeterValue) SampledValue() []SampledValue {
	if m.sampledValue == nil {
		return nil
	}

	copiedValues := make([]SampledValue, len(m.sampledValue))
	copy(copiedValues, m.sampledValue)

	return copiedValues
}

// String returns a text form of the [MeterValue] for debugging. It lists
// each field that is set, in spec order, under its spec field name.
// Lists show only their length. For example:
//
//	MeterValue{timestamp: 2025-01-02T15:04:05Z, sampledValue: [1 item]}
//
// The format may change between releases; do not parse it.
func (m MeterValue) String() string {
	result := "MeterValue{timestamp: " + m.timestamp.String()
	result += ", sampledValue: [" + itemCount(len(m.sampledValue)) + "]"
	result += "}"

	return result
}

// validate reports whether the [MeterValue] meets the rules of section 7.33.
// It returns nil for every value from [NewMeterValue].
//
// The zero value MeterValue{} does not pass: it has no sampledValue, and
// the cardinality of sampledValue is 1..* (section 7.33). For the zero
// value, validate returns a [*ValidationError] for sampledValue that wraps
// [ErrEmptyValue]. NewMeterValue calls validate on the value it builds.
// validate never panics.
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
