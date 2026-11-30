package ocpp16types

import "testing"

func TestNewMeterValue_ReusesSampledValues(t *testing.T) {
	t.Parallel()

	values := []SampledValue{mustSampledValue(t, "1250")}

	meterValue, err := NewMeterValue(MeterValueFields{
		Timestamp:    mustDateTime(t, "2025-01-02T15:00:00Z"),
		SampledValue: values,
	})
	if err != nil {
		t.Fatalf("NewMeterValue() error = %v", err)
	}

	values[firstIndex] = SampledValue{}

	wantString(
		t,
		"SampledValue()[0].Value()",
		meterValue.SampledValue()[firstIndex].Value(),
		"1250",
	)
	wantString(
		t,
		"Timestamp()",
		meterValue.Timestamp().String(),
		"2025-01-02T15:00:00Z",
	)
	wantString(
		t,
		"String()",
		meterValue.String(),
		"MeterValue{timestamp: 2025-01-02T15:00:00Z, sampledValue: [1 item]}",
	)
}

func TestNewMeterValue_NoSampledValue(t *testing.T) {
	t.Parallel()

	_, err := NewMeterValue(MeterValueFields{
		Timestamp:    mustDateTime(t, "2025-01-02T15:00:00Z"),
		SampledValue: nil,
	})

	requireValidationError(t, err, ValidationError{
		Field:   "sampledValue",
		Type:    "SampledValue",
		Value:   "",
		Rule:    "Required. One or more measured values [cardinality 1..*]",
		Section: "7.33",
		Err:     ErrEmptyValue,
	})
}

func TestMeterValue_ZeroValueSampledValue(t *testing.T) {
	t.Parallel()

	if got := (MeterValue{}).SampledValue(); got != nil {
		t.Errorf("SampledValue() = %v, want nil", got)
	}
}

func TestMeterValue_SampledValueReturnsCopy(t *testing.T) {
	t.Parallel()

	meterValue, err := NewMeterValue(MeterValueFields{
		Timestamp:    mustDateTime(t, "2025-01-02T15:00:00Z"),
		SampledValue: []SampledValue{mustSampledValue(t, "1250")},
	})
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	samples := meterValue.SampledValue()
	samples[firstIndex] = SampledValue{}

	if got := meterValue.SampledValue()[firstIndex].Value(); got != "1250" {
		t.Errorf(
			ErrorMethodMismatch,
			"SampledValue()[0].Value() after a change to a copy",
			got,
			"1250",
		)
	}
}

// TestNewMeterValue_NoSizeLimit checks that NewMeterValue adds no maximum
// number of sampled values, because section 7.33 states none.
func TestNewMeterValue_NoSizeLimit(t *testing.T) {
	t.Parallel()

	const sampleCount = 10000

	samples := make([]SampledValue, sampleCount)
	for i := range sampleCount {
		samples[i] = mustSampledValue(t, "1250")
	}

	meterValue, err := NewMeterValue(MeterValueFields{
		Timestamp:    mustDateTime(t, "2025-01-02T15:00:00Z"),
		SampledValue: samples,
	})
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if got := len(meterValue.SampledValue()); got != sampleCount {
		t.Errorf(ErrorMethodMismatch, "len(SampledValue())", got, sampleCount)
	}
}
