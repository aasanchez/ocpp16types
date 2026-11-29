package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ResetType("")

// ResetType is the OCPP 1.6 enumeration ResetType: "Type of reset requested
// by Reset.req."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.42 ResetType.
type ResetType string

// [ResetType] values, as defined in OCPP 1.6 Edition 2, section 7.42.
const (
	// ResetTypeHard is "Hard": "Restart (all) the hardware, the Charge
	// Point is not required to gracefully stop ongoing transaction. If
	// possible the Charge Point sends a StopTransaction.req for
	// previously ongoing transactions after having restarted and having
	// been accepted by the Central System via a BootNotification.conf.
	// This is a last resort solution for a not correctly functioning
	// Charge Point, by sending a "hard" reset, (queued) information
	// might get lost."
	ResetTypeHard ResetType = "Hard"
	// ResetTypeSoft is "Soft": "Stop ongoing transactions gracefully and
	// sending StopTransaction.req for every ongoing transaction. It
	// should then restart the application software (if possible,
	// otherwise restart the processor/controller)."
	ResetTypeSoft ResetType = "Soft"
)

// IsValid reports whether the value is one of the [ResetType] values in OCPP
// 1.6 Edition 2, section 7.42.
func (r ResetType) IsValid() bool {
	switch r {
	case ResetTypeHard, ResetTypeSoft:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (r ResetType) String() string {
	return string(r)
}

// ParseResetType returns the [ResetType] whose value is exactly input, as
// spelled in OCPP 1.6 Edition 2, section 7.42. The match is case-sensitive and
// input is not trimmed. For example, ParseResetType("Hard") returns
// ResetTypeHard, but ParseResetType("hard") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ResetType values of section 7.42.
func ParseResetType(input string) (ResetType, error) {
	return parseEnum[ResetType](input, "ResetType", "7.42")
}
