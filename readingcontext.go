package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ReadingContext("")

// ReadingContext is the OCPP 1.6 enumeration ReadingContext: "Values of the
// context field of a value in SampledValue."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.35 ReadingContext.
type ReadingContext string

// [ReadingContext] values, as defined in OCPP 1.6 Edition 2, section 7.35.
const (
	// ReadingContextInterruptionBegin is "Interruption.Begin": "Value
	// taken at start of interruption."
	ReadingContextInterruptionBegin ReadingContext = "Interruption.Begin"
	// ReadingContextInterruptionEnd is "Interruption.End": "Value taken
	// when resuming after interruption."
	ReadingContextInterruptionEnd ReadingContext = "Interruption.End"
	// ReadingContextOther is "Other": "Value for any other situations."
	ReadingContextOther ReadingContext = "Other"
	// ReadingContextSampleClock is "Sample.Clock": "Value taken at clock
	// aligned interval."
	ReadingContextSampleClock ReadingContext = "Sample.Clock"
	// ReadingContextSamplePeriodic is "Sample.Periodic": "Value taken as
	// periodic sample relative to start time of transaction."
	ReadingContextSamplePeriodic ReadingContext = "Sample.Periodic"
	// ReadingContextTransactionBegin is "Transaction.Begin": "Value
	// taken at start of transaction."
	ReadingContextTransactionBegin ReadingContext = "Transaction.Begin"
	// ReadingContextTransactionEnd is "Transaction.End": "Value taken at
	// end of transaction."
	ReadingContextTransactionEnd ReadingContext = "Transaction.End"
	// ReadingContextTrigger is "Trigger": "Value taken in response to a
	// TriggerMessage.req"
	ReadingContextTrigger ReadingContext = "Trigger"
)

// IsValid reports whether the value is one of the [ReadingContext] values in
// OCPP 1.6 Edition 2, section 7.35.
func (r ReadingContext) IsValid() bool {
	switch r {
	case ReadingContextInterruptionBegin,
		ReadingContextInterruptionEnd,
		ReadingContextOther,
		ReadingContextSampleClock,
		ReadingContextSamplePeriodic,
		ReadingContextTransactionBegin,
		ReadingContextTransactionEnd,
		ReadingContextTrigger:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (r ReadingContext) String() string {
	return string(r)
}

// ParseReadingContext returns the [ReadingContext] whose value is exactly input,
// as spelled in OCPP 1.6 Edition 2, section 7.35. The match is case-sensitive
// and input is not trimmed. For example,
// ParseReadingContext("Interruption.Begin") returns
// ReadingContextInterruptionBegin, but ParseReadingContext("interruption.begin")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ReadingContext values of section 7.35.
func ParseReadingContext(input string) (ReadingContext, error) {
	return parseEnum[ReadingContext](input, "ReadingContext", "7.35")
}
