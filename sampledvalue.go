package ocpp16types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*SampledValue)(nil)

// SampledValueFields holds the validated fields of a [SampledValue]
// (section 7.43). [NewSampledValue] checks them. Use Parse<Enum> functions,
// such as [ParseMeasurand], to build the enumeration fields from text. Set an
// optional field to nil to leave it absent.
type SampledValueFields struct {
	// Value is value, String, 1..1. Spec: "Required. Value as a 'Raw'
	// (decimal) number or 'SignedData'. Field Type is 'string' to allow for
	// digitally signed data readings."
	//
	// Section 7.43 sets no minimum or maximum length, so an empty string is
	// a valid value. "Required" means the field must be present; Go always
	// sets it. Section 2.2 defines String as "Case Sensitive String. Only
	// printable ASCII allowed.", so every character must be in the range
	// 32-126.
	Value string
	// Context is context, [ReadingContext], 0..1 (section 7.35). Spec:
	// "Optional. Type of detail value: start, end or sample. Default =
	// 'Sample.Periodic'"
	Context *ReadingContext
	// Format is format, [ValueFormat], 0..1 (section 7.49). Spec: "Optional.
	// Raw or signed data. Default = 'Raw'"
	Format *ValueFormat
	// Measurand is measurand, Measurand, 0..1 (section 7.31). Spec:
	// "Optional. Type of measurement. Default =
	// 'Energy.Active.Import.Register'"
	Measurand *Measurand
	// Phase is phase, Phase, 0..1 (section 7.34). Spec: "When phase is
	// absent, the measured value is interpreted as an overall value."
	Phase *Phase
	// Location is location, Location, 0..1 (section 7.30). Spec: "Optional.
	// Location of measurement. Default='Outlet'"
	Location *Location
	// Unit is unit, [UnitOfMeasure], 0..1 (section 7.45). Spec: "Optional.
	// Unit of the value. Default = 'Wh' if the (default) measurand is an
	// 'Energy' type."
	Unit *UnitOfMeasure
}

// SampledValue represents a single sampled value as defined in OCPP 1.6
// section 7.43: "Single sampled value in MeterValues. Each value can be
// accompanied by optional fields."
//
// Fields: value (String, 1..1), context ([ReadingContext], 0..1), format
// ([ValueFormat], 0..1), measurand ([Measurand], 0..1), phase ([Phase], 0..1),
// location ([Location], 0..1) and unit ([UnitOfMeasure], 0..1). An absent
// optional field is nil; this type does not fill in the spec defaults.
//
// The value field has the field type String. Section 2.2 defines String as
// "Case Sensitive String. Only printable ASCII allowed."
//
// Do not compare two SampledValue values with ==. SampledValue keeps each
// optional field as a pointer to a private copy, so == compares the pointers:
// two values with the same fields are not == when an optional field is set.
// Compare the accessors one by one instead; for an optional field, check for
// nil first, then compare the values.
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

// NewSampledValue creates a new [SampledValue] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue] unless
// stated otherwise. The rules:
//   - Value contains only printable ASCII characters (32-126), because its
//     field type is String (sections 2.2 and 7.43). A value with any other
//     character, such as "°" or a control character, fails. An empty Value
//     is valid.
//   - Each optional field that is set holds a value of its enumeration:
//     Context (7.35), Format (7.49), [Measurand] (7.31), [Phase] (7.34),
//     [Location] (7.30) and Unit (7.45). A field that points to an empty
//     string wraps [ErrEmptyValue].
//
// Not checked, because the spec describes these links but states no rule
// (no SHALL or MUST, and no grammar or table of allowed values):
//   - Value against Format. Section 7.43 says value is "a 'Raw' (decimal)
//     number or 'SignedData'", and section 7.49 says Raw is "Data is to be
//     interpreted as integer/decimal numeric data." and SignedData is
//     "Data is represented as a signed binary data block, encoded as hex
//     data." The field type of value is String, so any printable ASCII
//     text is accepted, also when it is not a number or not hex.
//   - Phase against Measurand. Sections 7.34 and 7.43 say "not all values
//     of phase are applicable to all Measurands", but give no table.
//   - Unit against Measurand. Section 7.43 gives the default unit, "Wh if
//     the (default) measurand is an 'Energy' type", and section 7.31 says
//     the unit of Frequency is Hertz, which UnitOfMeasure (7.45) does not
//     list. The spec states no rule that links a unit to a measurand.
//
// Interpreting a value, for example parsing a Raw number or checking a
// signature, is the work of the application.
//
// Size: Value is a String, and the spec states no maximum length for it
// (sections 2.2 and 7.43), so NewSampledValue accepts a Value of any
// length. Limit the size of untrusted input before you call
// NewSampledValue, for example in the transport layer.
func NewSampledValue(fields SampledValueFields) (SampledValue, error) {
	var errs []error

	if !isPrintableASCII(fields.Value) {
		errs = append(errs, invalidValue(
			"value",
			"String",
			fields.Value,
			printableASCIIRule,
			printableASCIISection,
		))
	}

	for _, err := range []error{
		checkOptionalEnum("context", fields.Context, "ReadingContext", "7.35"),
		checkOptionalEnum("format", fields.Format, "ValueFormat", "7.49"),
		checkOptionalEnum("measurand", fields.Measurand, "Measurand", "7.31"),
		checkOptionalEnum("phase", fields.Phase, "Phase", "7.34"),
		checkOptionalEnum("location", fields.Location, "Location", "7.30"),
		checkOptionalEnum("unit", fields.Unit, "UnitOfMeasure", "7.45"),
	} {
		if err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > errCountZero {
		return SampledValue{}, errors.Join(errs...)
	}

	return SampledValue{
		value:     fields.Value,
		context:   copyPointer(fields.Context),
		format:    copyPointer(fields.Format),
		measurand: copyPointer(fields.Measurand),
		phase:     copyPointer(fields.Phase),
		location:  copyPointer(fields.Location),
		unit:      copyPointer(fields.Unit),
	}, nil
}

// Value returns the spec field value (section 7.43), not the whole
// [SampledValue]. Spec: "Value as a 'Raw' (decimal) number or 'SignedData'."
// It can be an empty string, because the spec sets no minimum length.
//
// Value is the accessor of the field named value, like Context and Unit for
// the other fields. It returns the field in its spec type, String (section
// 2.2), which is a Go string.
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

// String returns a text form of the [SampledValue] for debugging. It lists
// each field that is set, in spec order, under its spec field name.
// For example:
//
//	SampledValue{value: 1234, measurand: Energy.Active.Import.Register}
//
// The format may change between releases; do not parse it.
func (s SampledValue) String() string {
	result := "SampledValue{value: " + s.value

	if s.context != nil {
		result += ", context: " + s.context.String()
	}

	if s.format != nil {
		result += ", format: " + s.format.String()
	}

	if s.measurand != nil {
		result += ", measurand: " + s.measurand.String()
	}

	if s.phase != nil {
		result += ", phase: " + s.phase.String()
	}

	if s.location != nil {
		result += ", location: " + s.location.String()
	}

	if s.unit != nil {
		result += ", unit: " + s.unit.String()
	}

	result += "}"

	return result
}
