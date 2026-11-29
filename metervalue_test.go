package ocpp16types

import (
	"testing"
)

const testExpectedSamples = 2

func TestNewMeterValue_Valid(t *testing.T) {
	t.Parallel()

	input := MeterValueInput{
		Timestamp: testTimestamp,
		SampledValue: []SampledValueInput{
			{
				Value:     testSampledValueStr,
				Context:   nil,
				Format:    nil,
				Measurand: nil,
				Phase:     nil,
				Location:  nil,
				Unit:      nil,
			},
		},
	}

	_, err := NewMeterValue(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}
}

func TestNewMeterValue_InvalidTimestamp(t *testing.T) {
	t.Parallel()

	input := MeterValueInput{
		Timestamp: "bad",
		SampledValue: []SampledValueInput{
			{
				Value:     testSampledValueStr,
				Context:   nil,
				Format:    nil,
				Measurand: nil,
				Phase:     nil,
				Location:  nil,
				Unit:      nil,
			},
		},
	}

	_, err := NewMeterValue(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "invalid Timestamp")
	}
}

func TestNewMeterValue_EmptySampledValues(t *testing.T) {
	t.Parallel()

	input := MeterValueInput{
		Timestamp:    testTimestamp,
		SampledValue: []SampledValueInput{},
	}

	_, err := NewMeterValue(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "empty SampledValue")
	}
}

func TestNewMeterValue_InvalidSampledValue(t *testing.T) {
	t.Parallel()

	input := MeterValueInput{
		Timestamp: testTimestamp,
		SampledValue: []SampledValueInput{
			{
				Value:     "\xff\xfe",
				Context:   nil,
				Format:    nil,
				Measurand: nil,
				Phase:     nil,
				Location:  nil,
				Unit:      nil,
			},
		},
	}

	_, err := NewMeterValue(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "invalid SampledValue")
	}
}

func TestMeterValue_SampledValue_Nil(t *testing.T) {
	t.Parallel()

	mv := MeterValue{
		sampledValue: nil,
	}

	if mv.SampledValue() != nil {
		t.Error("SampledValue() should be nil for nil slice")
	}
}

func TestMeterValue_String(t *testing.T) {
	t.Parallel()

	input := MeterValueInput{
		Timestamp: testTimestamp,
		SampledValue: []SampledValueInput{
			{
				Value:     testSampledValueStr,
				Context:   nil,
				Format:    nil,
				Measurand: nil,
				Phase:     nil,
				Location:  nil,
				Unit:      nil,
			},
		},
	}

	meterVal, err := NewMeterValue(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	expected := "MeterValue{Timestamp: 2024-01-15T10:30:00Z, SampledValue: [1 items]}"
	if meterVal.String() != expected {
		t.Errorf(
			ErrorMethodMismatch,
			"MeterValue.String()",
			meterVal.String(),
			expected,
		)
	}
}

func TestNewMeterValue_Getters(t *testing.T) {
	t.Parallel()

	input := MeterValueInput{
		Timestamp: testTimestamp,
		SampledValue: []SampledValueInput{
			{
				Value:     testSampledValueStr,
				Context:   nil,
				Format:    nil,
				Measurand: nil,
				Phase:     nil,
				Location:  nil,
				Unit:      nil,
			},
			{
				Value:     "100.0",
				Context:   nil,
				Format:    nil,
				Measurand: nil,
				Phase:     nil,
				Location:  nil,
				Unit:      nil,
			},
		},
	}

	meterVal, err := NewMeterValue(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	timestamp := meterVal.Timestamp()
	if timestamp.String() != testTimestamp {
		t.Errorf(
			ErrorMethodMismatch,
			"MeterValue.Timestamp()",
			timestamp.String(),
			testTimestamp,
		)
	}

	samples := meterVal.SampledValue()
	if len(samples) != testExpectedSamples {
		t.Errorf(
			ErrorMethodMismatch,
			"len(MeterValue.SampledValue())",
			len(samples),
			testExpectedSamples,
		)
	}
}

func TestMeterValue_SampledValueReturnsCopy(t *testing.T) {
	t.Parallel()

	meterVal, err := NewMeterValue(MeterValueInput{
		Timestamp: testTimestamp,
		SampledValue: []SampledValueInput{
			{
				Value:     testSampledValueStr,
				Context:   nil,
				Format:    nil,
				Measurand: nil,
				Phase:     nil,
				Location:  nil,
				Unit:      nil,
			},
		},
	})
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	samples := meterVal.SampledValue()
	samples[0] = SampledValue{}

	if got := meterVal.SampledValue()[0].Value(); got != testSampledValueStr {
		t.Errorf(
			ErrorMethodMismatch,
			"SampledValue()[0].Value() after a change to a copy",
			got,
			testSampledValueStr,
		)
	}
}

// TestNewMeterValue_NoSizeLimit checks that NewMeterValue adds no maximum
// number of sampled values (section 7.33 states none) and reports one error
// for each invalid entry.
func TestNewMeterValue_NoSizeLimit(t *testing.T) {
	t.Parallel()

	const sampleCount = 10000

	valid := make([]SampledValueInput, sampleCount)
	invalid := make([]SampledValueInput, sampleCount)

	for i := range sampleCount {
		valid[i] = SampledValueInput{Value: testSampledValueStr}
		invalid[i] = SampledValueInput{Value: "\x01"}
	}

	meterVal, err := NewMeterValue(MeterValueInput{
		Timestamp:    testTimestamp,
		SampledValue: valid,
	})
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if got := len(meterVal.SampledValue()); got != sampleCount {
		t.Errorf(ErrorMethodMismatch, "len(SampledValue())", got, sampleCount)
	}

	_, err = NewMeterValue(MeterValueInput{
		Timestamp:    testTimestamp,
		SampledValue: invalid,
	})

	if got := len(ValidationErrors(err)); got != sampleCount {
		t.Errorf(ErrorMethodMismatch, "len(ValidationErrors(err))", got, sampleCount)
	}
}
