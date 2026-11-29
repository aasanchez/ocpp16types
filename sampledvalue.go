package ocpp16types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*SampledValue)(nil)

// SampledValueInput holds the raw fields of a SampledValue (section 7.43).
// NewSampledValue validates them.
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
	// Context is context, ReadingContext, 0..1 (section 7.35). Spec:
	// "Optional. Type of detail value: start, end or sample. Default =
	// 'Sample.Periodic'"
	Context *string
	// Format is format, ValueFormat, 0..1 (section 7.49). Spec: "Optional.
	// Raw or signed data. Default = 'Raw'"
	Format *string
	// Measurand is measurand, Measurand, 0..1 (section 7.31). Spec:
	// "Optional. Type of measurement. Default =
	// 'Energy.Active.Import.Register'"
	Measurand *string
	// Phase is phase, Phase, 0..1 (section 7.34). Spec: "When phase is
	// absent, the measured value is interpreted as an overall value."
	Phase *string
	// Location is location, Location, 0..1 (section 7.30). Spec: "Optional.
	// Location of measurement. Default='Outlet'"
	Location *string
	// Unit is unit, UnitOfMeasure, 0..1 (section 7.45). Spec: "Optional.
	// Unit of the value. Default = 'Wh' if the (default) measurand is an
	// 'Energy' type."
	Unit *string
}

// SampledValue represents a single sampled value as defined in OCPP 1.6
// section 7.43: "Single sampled value in MeterValues. Each value can be
// accompanied by optional fields."
//
// Fields: value (String, 1..1), context (ReadingContext, 0..1), format
// (ValueFormat, 0..1), measurand (Measurand, 0..1), phase (Phase, 0..1),
// location (Location, 0..1) and unit (UnitOfMeasure, 0..1). An absent
// optional field is nil; this type does not fill in the spec defaults.
//
// The value field has the field type String. Section 2.2 defines String as
// "Case Sensitive String. Only printable ASCII allowed."
//
// Spec: OCPP 1.6 Edition 2, section 7.43 SampledValue.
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

// Context returns a copy of context (section 7.43), or nil if the field is
// absent. When it is absent, the spec default is Sample.Periodic.
func (s SampledValue) Context() *ReadingContext {
	if s.context == nil {
		return nil
	}

	copiedContext := *s.context

	return &copiedContext
}

// Format returns a copy of format (section 7.43), or nil if the field is
// absent. When it is absent, the spec default is Raw.
func (s SampledValue) Format() *ValueFormat {
	if s.format == nil {
		return nil
	}

	copiedFormat := *s.format

	return &copiedFormat
}

// Measurand returns a copy of measurand (section 7.43), or nil if the field
// is absent. When it is absent, the spec default is
// Energy.Active.Import.Register.
func (s SampledValue) Measurand() *Measurand {
	if s.measurand == nil {
		return nil
	}

	copiedMeasurand := *s.measurand

	return &copiedMeasurand
}

// Phase returns a copy of phase (section 7.43), or nil if the field is
// absent. When it is absent, "the measured value is interpreted as an
// overall value".
func (s SampledValue) Phase() *Phase {
	if s.phase == nil {
		return nil
	}

	copiedPhase := *s.phase

	return &copiedPhase
}

// Location returns a copy of location (section 7.43), or nil if the field
// is absent. When it is absent, the spec default is Outlet.
func (s SampledValue) Location() *Location {
	if s.location == nil {
		return nil
	}

	copiedLocation := *s.location

	return &copiedLocation
}

// Unit returns a copy of unit (section 7.43), or nil if the field is
// absent. When it is absent, the spec default is Wh if the (default)
// measurand is an Energy type.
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
//
// It checks every field and returns an error that joins one
// *ValidationError for each rule that fails (see ValidationErrors). Each
// one wraps ErrInvalidValue unless stated otherwise. The rules:
//   - Value contains only printable ASCII characters (32-126), because its
//     field type is String (sections 2.2 and 7.43). A value with any other
//     character, such as "°" or a control character, fails. An empty Value
//     is valid.
//   - Each optional field that is set holds a value of its enumeration:
//     Context (7.35), Format (7.49), Measurand (7.31), Phase (7.34),
//     Location (7.30) and Unit (7.45).
//
// Size: Value is a String, and the spec states no maximum length for it
// (sections 2.2 and 7.43), so NewSampledValue accepts a Value of any
// length. Limit the size of untrusted input before you call
// NewSampledValue, for example in the transport layer.
func NewSampledValue(input SampledValueInput) (SampledValue, error) {
	validated, errs := validateSampledValueInput(input)
	if errs != nil {
		return SampledValue{}, errors.Join(errs...)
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
			invalidValue(
				"value",
				"String",
				value,
				printableASCIIRule,
				printableASCIISection,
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
			invalidEnum("context", "ReadingContext", *context, "7.35"),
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
			invalidEnum("format", "ValueFormat", *format, "7.49"),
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
			invalidEnum("measurand", "Measurand", *measurand, "7.31"),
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
			invalidEnum("phase", "Phase", *phase, "7.34"),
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
			invalidEnum("location", "Location", *location, "7.30"),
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
			invalidEnum("unit", "UnitOfMeasure", *unit, "7.45"),
		)
	}

	return &unitOfMeasure, errs
}
