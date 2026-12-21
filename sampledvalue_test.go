//go:build !functional && !integration

package ocpp16types

import "testing"

func TestNewSampledValue_AllFields(t *testing.T) {
	t.Parallel()

	context := ReadingContextSamplePeriodic
	format := ValueFormatRaw
	measurand := MeasurandEnergyActiveImportRegister
	phase := PhaseL1
	location := LocationOutlet
	unit := UnitOfMeasureKWh
	fields := SampledValueFields{
		Value:     "12.5",
		Context:   &context,
		Format:    &format,
		Measurand: &measurand,
		Phase:     &phase,
		Location:  &location,
		Unit:      &unit,
	}

	sampledValue, err := NewSampledValue(fields)
	if err != nil {
		t.Fatalf("NewSampledValue() error = %v", err)
	}

	*fields.Unit = UnitOfMeasureWh

	wantString(t, "Value()", sampledValue.Value(), "12.5")
	wantString(
		t,
		"Context()",
		sampledValue.Context().String(),
		"Sample.Periodic",
	)
	wantString(t, "Format()", sampledValue.Format().String(), "Raw")
	wantString(
		t,
		"Measurand()",
		sampledValue.Measurand().String(),
		"Energy.Active.Import.Register",
	)
	wantString(t, "Phase()", sampledValue.Phase().String(), "L1")
	wantString(t, "Location()", sampledValue.Location().String(), "Outlet")
	wantString(t, "Unit()", sampledValue.Unit().String(), "kWh")
	wantString(
		t,
		"String()",
		sampledValue.String(),
		"SampledValue{value: 12.5, context: Sample.Periodic, format: Raw, "+
			"measurand: Energy.Active.Import.Register, phase: L1, "+
			"location: Outlet, unit: kWh}",
	)
}

func TestNewSampledValue_Minimal(t *testing.T) {
	t.Parallel()

	// Section 7.43 sets no minimum length, so an empty value is valid.
	sampledValue, err := NewSampledValue(SampledValueFields{
		Value:     "",
		Context:   nil,
		Format:    nil,
		Measurand: nil,
		Phase:     nil,
		Location:  nil,
		Unit:      nil,
	})
	if err != nil {
		t.Fatalf("NewSampledValue() error = %v", err)
	}

	if sampledValue.Context() != nil || sampledValue.Format() != nil ||
		sampledValue.Measurand() != nil || sampledValue.Phase() != nil ||
		sampledValue.Location() != nil || sampledValue.Unit() != nil {
		t.Errorf(
			"NewSampledValue() = %v, want no optional fields",
			sampledValue,
		)
	}

	wantString(t, "String()", sampledValue.String(), "SampledValue{value: }")
}

func TestNewSampledValue_NotPrintableASCII(t *testing.T) {
	t.Parallel()

	_, err := NewSampledValue(SampledValueFields{
		Value:     "12 °C",
		Context:   nil,
		Format:    nil,
		Measurand: nil,
		Phase:     nil,
		Location:  nil,
		Unit:      nil,
	})

	requireValidationError(t, err, ValidationError{
		Field:   "value",
		Type:    "String",
		Value:   "12 °C",
		Rule:    printableASCIIRule,
		Section: printableASCIISection,
		Err:     ErrInvalidValue,
	})
}

func TestNewSampledValue_InvalidEnums(t *testing.T) {
	t.Parallel()

	context := ReadingContext(testUnknownValue)
	format := ValueFormat(testUnknownValue)
	measurand := Measurand(testUnknownValue)
	phase := Phase("L4")
	location := Location(testUnknownValue)
	unit := UnitOfMeasure(testUnknownValue)

	_, err := NewSampledValue(SampledValueFields{
		Value:     "1",
		Context:   &context,
		Format:    &format,
		Measurand: &measurand,
		Phase:     &phase,
		Location:  &location,
		Unit:      &unit,
	})

	assertFields(t, err, []string{
		"context",
		"format",
		"measurand",
		"phase",
		"location",
		"unit",
	})
}

func TestNewSampledValue_EmptyEnum(t *testing.T) {
	t.Parallel()

	unit := UnitOfMeasure("")

	_, err := NewSampledValue(SampledValueFields{
		Value:     "1",
		Context:   nil,
		Format:    nil,
		Measurand: nil,
		Phase:     nil,
		Location:  nil,
		Unit:      &unit,
	})

	requireValidationError(t, err, ValidationError{
		Field: "unit",
		Type:  "UnitOfMeasure",
		Value: "",
		Rule: "the empty string is not a value of the UnitOfMeasure " +
			"enumeration",
		Section: "7.45",
		Err:     ErrEmptyValue,
	})
}
