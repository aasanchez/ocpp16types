package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = Location("")

// Location is the OCPP 1.6 enumeration Location: "Allowable values of the
// optional "location" field of a value element in SampledValue."
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.30 Location.
type Location string

// [Location] values, as defined in OCPP 1.6 Edition 2, section 7.30.
const (
	// LocationBody is "Body": "Measurement inside body of Charge Point
	// (e.g. Temperature)"
	LocationBody Location = "Body"
	// LocationCable is "Cable": "Measurement taken from cable between EV
	// and Charge Point"
	LocationCable Location = "Cable"
	// LocationEV is "EV": "Measurement taken by EV"
	LocationEV Location = "EV"
	// LocationInlet is "Inlet": "Measurement at network ("grid") inlet
	// connection"
	LocationInlet Location = "Inlet"
	// LocationOutlet is "Outlet": "Measurement at a Connector. Default
	// value"
	LocationOutlet Location = "Outlet"
)

// IsValid reports whether the value is one of the [Location] values in OCPP 1.6
// Edition 2, section 7.30.
func (l Location) IsValid() bool {
	switch l {
	case LocationBody, LocationCable, LocationEV, LocationInlet, LocationOutlet:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (l Location) String() string {
	return string(l)
}

// ParseLocation returns the [Location] whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.30. The match is case-sensitive and
// input is not trimmed. For example, ParseLocation("Body") returns
// LocationBody, but ParseLocation("body") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     Location values of section 7.30.
func ParseLocation(input string) (Location, error) {
	return parseEnum[Location](input, "Location", "7.30")
}
