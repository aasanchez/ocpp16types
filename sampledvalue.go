package ocpp16types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*SampledValue)(nil)

// errSampledValueNotPrintableASCII is returned when SampledValue.value holds
// a character outside the printable ASCII range (32-126).
var errSampledValueNotPrintableASCII = errors.New(
	"String: value contains non-printable ASCII characters",
)

// SampledValueInput represents the raw input data for creating a SampledValue.
type SampledValueInput struct {
	// Required: The measurement value (OCPP 1.6 section 7.43, field type
	// String, cardinality 1..1). The spec says: "Value as a 'Raw' (decimal)
	// number or 'SignedData'. Field Type is 'string' to allow for digitally
	// signed data readings."
	//
	// Section 7.43 sets no minimum or maximum length, so an empty string is
	// a valid value. "Required" means the field must be present; Go always
	// sets it. Section 2.2 defines String as "Case Sensitive String. Only
	// printable ASCII allowed.", so every character must be in the range
	// 32-126.
	Value string
	// Optional: The reading context.
	Context *string
	// Optional: The value format.
	Format *string
	// Optional: The type of measurement.
	Measurand *string
	// Optional: The phase of the measurement.
	Phase *string
	// Optional: The location of the measurement.
	Location *string
	// Optional: The unit of the measurement.
	Unit *string
}

// SampledValue represents a single sampled value as defined in OCPP 1.6
// section 7.43: "Single sampled value in MeterValues. Each value can be
// accompanied by optional fields."
//
// The value field has the field type String. Section 2.2 defines String as
// "Case Sensitive String. Only printable ASCII allowed."
type SampledValue struct {
	value     string
	context   *ReadingContext
	format    *ValueFormat
	measurand *Measurand
	phase     *Phase
	location  *Location
	unit      *UnitOfMeasure
}

// Value returns the measurement value (OCPP 1.6 section 7.43). It can be
// an empty string, because the spec sets no minimum length.
func (s SampledValue) Value() string {
	return s.value
}

// Context returns a defensive copy of the reading context, or nil if not set.
func (s SampledValue) Context() *ReadingContext {
	if s.context == nil {
		return nil
	}

	copiedContext := *s.context

	return &copiedContext
}

// Format returns a defensive copy of the value format, or nil if not set.
func (s SampledValue) Format() *ValueFormat {
	if s.format == nil {
		return nil
	}

	copiedFormat := *s.format

	return &copiedFormat
}

// Measurand returns a defensive copy of the measurand, or nil if not set.
func (s SampledValue) Measurand() *Measurand {
	if s.measurand == nil {
		return nil
	}

	copiedMeasurand := *s.measurand

	return &copiedMeasurand
}

// Phase returns a defensive copy of the phase, or nil if not set.
func (s SampledValue) Phase() *Phase {
	if s.phase == nil {
		return nil
	}

	copiedPhase := *s.phase

	return &copiedPhase
}

// Location returns a defensive copy of the location, or nil if not set.
func (s SampledValue) Location() *Location {
	if s.location == nil {
		return nil
	}

	copiedLocation := *s.location

	return &copiedLocation
}

// Unit returns a defensive copy of the unit of measure, or nil if not set.
func (s SampledValue) Unit() *UnitOfMeasure {
	if s.unit == nil {
		return nil
	}

	copiedUnit := *s.unit

	return &copiedUnit
}

// String implements the fmt.Stringer interface, returning a human-readable
// representation of the SampledValue for debugging purposes.
func (s SampledValue) String() string {
	result := "SampledValue{Value: " + s.value

	if s.context != nil {
		result += ", Context: " + s.context.String()
	}

	if s.format != nil {
		result += ", Format: " + s.format.String()
	}

	if s.measurand != nil {
		result += ", Measurand: " + s.measurand.String()
	}

	if s.phase != nil {
		result += ", Phase: " + s.phase.String()
	}

	if s.location != nil {
		result += ", Location: " + s.location.String()
	}

	if s.unit != nil {
		result += ", Unit: " + s.unit.String()
	}

	result += "}"

	return result
}

// sampledValueValidation holds validated fields during construction.
type sampledValueValidation struct {
	value     string
	context   *ReadingContext
	format    *ValueFormat
	measurand *Measurand
	phase     *Phase
	location  *Location
	unit      *UnitOfMeasure
}

// NewSampledValue creates a new SampledValue from the given input.
// It validates all fields and accumulates errors, returning them together.
//
// Value must contain only printable ASCII characters (32-126), because its
// field type is String (sections 2.2 and 7.43). A value with any other
// character, such as "°" or a control character, returns an error that
// wraps ErrInvalidValue.
func NewSampledValue(input SampledValueInput) (SampledValue, error) {
	validated, errs := validateSampledValueInput(input)
	if errs != nil {
		return SampledValue{}, fmt.Errorf(
			"NewSampledValue: %w",
			errors.Join(errs...),
		)
	}

	return SampledValue(validated), nil
}

func validateSampledValueInput(
	input SampledValueInput,
) (sampledValueValidation, []error) {
	var errs []error

	var validated sampledValueValidation

	validated.value, errs = validateSampledValueValue(input.Value, errs)
	validated.context, errs = validateSampledValueContext(input.Context, errs)
	validated.format, errs = validateSampledValueFormat(input.Format, errs)
	validated.measurand, errs = validateSampledValueMeasurand(
		input.Measurand,
		errs,
	)
	validated.phase, errs = validateSampledValuePhase(input.Phase, errs)
	validated.location, errs = validateSampledValueLocation(
		input.Location,
		errs,
	)
	validated.unit, errs = validateSampledValueUnit(input.Unit, errs)

	return validated, errs
}

func validateSampledValueValue(
	value string,
	errs []error,
) (string, []error) {
	if !isPrintableASCII(value) {
		return "", append(
			errs,
			fmt.Errorf(
				errorFieldFormat,
				"Value",
				fmt.Errorf(
					"%w: %w",
					ErrInvalidValue,
					errSampledValueNotPrintableASCII,
				),
			),
		)
	}

	return value, errs
}

func validateSampledValueContext(
	context *string,
	errs []error,
) (*ReadingContext, []error) {
	if context == nil {
		return nil, errs
	}

	readingCtx := ReadingContext(*context)
	if !readingCtx.IsValid() {
		return nil, append(
			errs,
			fmt.Errorf(errorFieldFormat, "Context", ErrInvalidValue),
		)
	}

	return &readingCtx, errs
}

func validateSampledValueFormat(
	format *string,
	errs []error,
) (*ValueFormat, []error) {
	if format == nil {
		return nil, errs
	}

	valueFormat := ValueFormat(*format)
	if !valueFormat.IsValid() {
		return nil, append(
			errs,
			fmt.Errorf(errorFieldFormat, "Format", ErrInvalidValue),
		)
	}

	return &valueFormat, errs
}

func validateSampledValueMeasurand(
	measurand *string,
	errs []error,
) (*Measurand, []error) {
	if measurand == nil {
		return nil, errs
	}

	measurandVal := Measurand(*measurand)
	if !measurandVal.IsValid() {
		return nil, append(
			errs,
			fmt.Errorf(errorFieldFormat, "Measurand", ErrInvalidValue),
		)
	}

	return &measurandVal, errs
}

func validateSampledValuePhase(
	phase *string,
	errs []error,
) (*Phase, []error) {
	if phase == nil {
		return nil, errs
	}

	phaseVal := Phase(*phase)
	if !phaseVal.IsValid() {
		return nil, append(
			errs,
			fmt.Errorf(errorFieldFormat, "Phase", ErrInvalidValue),
		)
	}

	return &phaseVal, errs
}

func validateSampledValueLocation(
	location *string,
	errs []error,
) (*Location, []error) {
	if location == nil {
		return nil, errs
	}

	locationVal := Location(*location)
	if !locationVal.IsValid() {
		return nil, append(
			errs,
			fmt.Errorf(errorFieldFormat, "Location", ErrInvalidValue),
		)
	}

	return &locationVal, errs
}

func validateSampledValueUnit(
	unit *string,
	errs []error,
) (*UnitOfMeasure, []error) {
	if unit == nil {
		return nil, errs
	}

	unitOfMeasure := UnitOfMeasure(*unit)
	if !unitOfMeasure.IsValid() {
		return nil, append(
			errs,
			fmt.Errorf(errorFieldFormat, "Unit", ErrInvalidValue),
		)
	}

	return &unitOfMeasure, errs
}
