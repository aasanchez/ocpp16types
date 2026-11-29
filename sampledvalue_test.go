package ocpp16types

import (
	"errors"
	"strings"
	"testing"
)

const (
	testSampledValueStr = "42.5"
	errUnexpectedFmt    = "unexpected error: %v"
)

func TestNewSampledValue_MinimalValid(t *testing.T) {
	t.Parallel()

	input := SampledValueInput{
		Value:     testSampledValueStr,
		Context:   nil,
		Format:    nil,
		Measurand: nil,
		Phase:     nil,
		Location:  nil,
		Unit:      nil,
	}

	_, err := NewSampledValue(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}
}

func TestNewSampledValue_AllFields(t *testing.T) {
	t.Parallel()

	input := SampledValueInput{
		Value:     testSampledValueStr,
		Context:   new("Sample.Periodic"),
		Format:    new("Raw"),
		Measurand: new("Voltage"),
		Phase:     new("L1"),
		Location:  new("Outlet"),
		Unit:      new("V"),
	}

	sampledVal, err := NewSampledValue(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if sampledVal.Context() == nil {
		t.Errorf(ErrorWantNonNil, "SampledValue.Context()")
	}

	if sampledVal.Format() == nil {
		t.Errorf(ErrorWantNonNil, "SampledValue.Format()")
	}

	if sampledVal.Measurand() == nil {
		t.Errorf(ErrorWantNonNil, "SampledValue.Measurand()")
	}

	if sampledVal.Phase() == nil {
		t.Errorf(ErrorWantNonNil, "SampledValue.Phase()")
	}

	if sampledVal.Location() == nil {
		t.Errorf(ErrorWantNonNil, "SampledValue.Location()")
	}

	if sampledVal.Unit() == nil {
		t.Errorf(ErrorWantNonNil, "SampledValue.Unit()")
	}
}

func TestNewSampledValue_EmptyValueAllowed(t *testing.T) {
	t.Parallel()

	input := SampledValueInput{
		Value:     "",
		Context:   nil,
		Format:    nil,
		Measurand: nil,
		Phase:     nil,
		Location:  nil,
		Unit:      nil,
	}

	// OCPP 1.6 section 7.43 sets no minimum length for value.
	sampledVal, err := NewSampledValue(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if sampledVal.Value() != "" {
		t.Errorf("Value() = %q, want empty string", sampledVal.Value())
	}
}

func TestNewSampledValue_InvalidContext(t *testing.T) {
	t.Parallel()

	input := SampledValueInput{
		Value:     testSampledValueStr,
		Context:   new(testBogus),
		Format:    nil,
		Measurand: nil,
		Phase:     nil,
		Location:  nil,
		Unit:      nil,
	}

	_, err := NewSampledValue(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "invalid Context")
	}
}

func TestNewSampledValue_InvalidFormat(t *testing.T) {
	t.Parallel()

	input := SampledValueInput{
		Value:     testSampledValueStr,
		Context:   nil,
		Format:    new(testBogus),
		Measurand: nil,
		Phase:     nil,
		Location:  nil,
		Unit:      nil,
	}

	_, err := NewSampledValue(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "invalid Format")
	}
}

func TestNewSampledValue_InvalidMeasurand(t *testing.T) {
	t.Parallel()

	input := SampledValueInput{
		Value:     testSampledValueStr,
		Context:   nil,
		Format:    nil,
		Measurand: new(testBogus),
		Phase:     nil,
		Location:  nil,
		Unit:      nil,
	}

	_, err := NewSampledValue(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "invalid Measurand")
	}
}

func TestNewSampledValue_InvalidPhase(t *testing.T) {
	t.Parallel()

	input := SampledValueInput{
		Value:     testSampledValueStr,
		Context:   nil,
		Format:    nil,
		Measurand: nil,
		Phase:     new(testBogus),
		Location:  nil,
		Unit:      nil,
	}

	_, err := NewSampledValue(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "invalid Phase")
	}
}

func TestNewSampledValue_InvalidLocation(t *testing.T) {
	t.Parallel()

	input := SampledValueInput{
		Value:     testSampledValueStr,
		Context:   nil,
		Format:    nil,
		Measurand: nil,
		Phase:     nil,
		Location:  new(testBogus),
		Unit:      nil,
	}

	_, err := NewSampledValue(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "invalid Location")
	}
}

func TestNewSampledValue_InvalidUnit(t *testing.T) {
	t.Parallel()

	input := SampledValueInput{
		Value:     testSampledValueStr,
		Context:   nil,
		Format:    nil,
		Measurand: nil,
		Phase:     nil,
		Location:  nil,
		Unit:      new(testBogus),
	}

	_, err := NewSampledValue(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "invalid Unit")
	}
}

func TestSampledValue_String_Minimal(t *testing.T) {
	t.Parallel()

	input := SampledValueInput{
		Value:     testSampledValueStr,
		Context:   nil,
		Format:    nil,
		Measurand: nil,
		Phase:     nil,
		Location:  nil,
		Unit:      nil,
	}

	sampledVal, err := NewSampledValue(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	expected := "SampledValue{Value: 42.5}"
	if sampledVal.String() != expected {
		t.Errorf(
			ErrorMethodMismatch,
			"SampledValue.String()",
			sampledVal.String(),
			expected,
		)
	}
}

func TestSampledValue_String_AllFields(t *testing.T) {
	t.Parallel()

	input := SampledValueInput{
		Value:     testSampledValueStr,
		Context:   new("Sample.Periodic"),
		Format:    new("Raw"),
		Measurand: new("Voltage"),
		Phase:     new("L1"),
		Location:  new("Outlet"),
		Unit:      new("V"),
	}

	sampledVal, err := NewSampledValue(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	expected := "SampledValue{Value: 42.5, Context: Sample.Periodic, Format: Raw, Measurand: Voltage, Phase: L1, Location: Outlet, Unit: V}"
	if sampledVal.String() != expected {
		t.Errorf(
			ErrorMethodMismatch,
			"SampledValue.String()",
			sampledVal.String(),
			expected,
		)
	}
}

func TestNewSampledValue_NilOptionals(t *testing.T) {
	t.Parallel()

	input := SampledValueInput{
		Value:     testSampledValueStr,
		Context:   nil,
		Format:    nil,
		Measurand: nil,
		Phase:     nil,
		Location:  nil,
		Unit:      nil,
	}

	sampledVal, err := NewSampledValue(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if sampledVal.Context() != nil {
		t.Errorf("SampledValue.Context() = %v, want nil", sampledVal.Context())
	}

	if sampledVal.Format() != nil {
		t.Errorf("SampledValue.Format() = %v, want nil", sampledVal.Format())
	}

	if sampledVal.Measurand() != nil {
		t.Errorf("SampledValue.Measurand() = %v, want nil",
			sampledVal.Measurand())
	}

	if sampledVal.Phase() != nil {
		t.Errorf("SampledValue.Phase() = %v, want nil", sampledVal.Phase())
	}

	if sampledVal.Location() != nil {
		t.Errorf("SampledValue.Location() = %v, want nil",
			sampledVal.Location())
	}

	if sampledVal.Unit() != nil {
		t.Errorf("SampledValue.Unit() = %v, want nil", sampledVal.Unit())
	}
}

func TestNewSampledValue_LongValue(t *testing.T) {
	t.Parallel()

	// Signed meter data is often longer than 500 characters.
	longValue := strings.Repeat("A", 2000)

	sampledValue, err := NewSampledValue(SampledValueInput{Value: longValue})
	if err != nil {
		t.Fatalf("NewSampledValue(2000 characters) error = %v, want nil", err)
	}

	if sampledValue.Value() != longValue {
		t.Errorf("Value() length = %d, want %d", len(sampledValue.Value()), len(longValue))
	}
}

func TestNewSampledValue_UnicodeValue(t *testing.T) {
	t.Parallel()

	const value = "12,5 °C"

	sampledValue, err := NewSampledValue(SampledValueInput{Value: value})
	if err != nil {
		t.Fatalf("NewSampledValue(%q) error = %v, want nil", value, err)
	}

	if sampledValue.Value() != value {
		t.Errorf("Value() = %q, want %q", sampledValue.Value(), value)
	}
}

func TestNewSampledValue_InvalidUTF8(t *testing.T) {
	t.Parallel()

	_, err := NewSampledValue(SampledValueInput{Value: "\xff\xfe"})
	if !errors.Is(err, ErrInvalidValue) {
		t.Errorf("NewSampledValue(invalid UTF-8) error = %v, want ErrInvalidValue", err)
	}
}
