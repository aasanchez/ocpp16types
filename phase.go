package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = Phase("")

// Phase is the OCPP 1.6 enumeration Phase: "Phase as used in SampledValue.
// Phase specifies how a measured value is to be interpreted. Please note that
// not all values of Phase are applicable to all Measurands."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.34 Phase.
type Phase string

// [Phase] values, as defined in OCPP 1.6 Edition 2, section 7.34.
const (
	// PhaseL1 is "L1": "Measured on L1"
	PhaseL1 Phase = "L1"
	// PhaseL2 is "L2": "Measured on L2"
	PhaseL2 Phase = "L2"
	// PhaseL3 is "L3": "Measured on L3"
	PhaseL3 Phase = "L3"
	// PhaseN is "N": "Measured on Neutral"
	PhaseN Phase = "N"
	// PhaseL1N is "L1-N": "Measured on L1 with respect to Neutral
	// conductor"
	PhaseL1N Phase = "L1-N"
	// PhaseL2N is "L2-N": "Measured on L2 with respect to Neutral
	// conductor"
	PhaseL2N Phase = "L2-N"
	// PhaseL3N is "L3-N": "Measured on L3 with respect to Neutral
	// conductor"
	PhaseL3N Phase = "L3-N"
	// PhaseL1L2 is "L1-L2": "Measured between L1 and L2"
	PhaseL1L2 Phase = "L1-L2"
	// PhaseL2L3 is "L2-L3": "Measured between L2 and L3"
	PhaseL2L3 Phase = "L2-L3"
	// PhaseL3L1 is "L3-L1": "Measured between L3 and L1"
	PhaseL3L1 Phase = "L3-L1"
)

// IsValid reports whether the value is one of the [Phase] values in OCPP 1.6
// Edition 2, section 7.34.
func (p Phase) IsValid() bool {
	switch p {
	case PhaseL1,
		PhaseL2,
		PhaseL3,
		PhaseN,
		PhaseL1N,
		PhaseL2N,
		PhaseL3N,
		PhaseL1L2,
		PhaseL2L3,
		PhaseL3L1:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (p Phase) String() string {
	return string(p)
}

// ParsePhase returns the [Phase] whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.34. The match is case-sensitive and
// input is not trimmed. For example, ParsePhase("L1") returns
// PhaseL1, but ParsePhase("l1") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the Phase
//     values of section 7.34.
func ParsePhase(input string) (Phase, error) {
	return parseEnum[Phase](input, "Phase", "7.34")
}
