package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = Location("")

// Location represents the location of measurement as defined in OCPP 1.6.
type Location string

// Alias for shorter constant names within this package.
type loc = Location

// Location enumeration values as defined in OCPP 1.6.
const (
	// LocationBody is a measurement inside the charge point body.
	LocationBody loc = "Body"
	// LocationCable is a measurement on the cable between charge point and EV.
	LocationCable loc = "Cable"
	// LocationEV is a measurement inside the EV.
	LocationEV loc = "EV"
	// LocationInlet is a measurement at the network/grid inlet connection.
	LocationInlet loc = "Inlet"
	// LocationOutlet is a measurement at the connector/outlet to EV.
	LocationOutlet loc = "Outlet"
)

// IsValid checks if the Location value is valid per OCPP 1.6.
func (l Location) IsValid() bool {
	switch l {
	case LocationBody, LocationCable, LocationEV, LocationInlet, LocationOutlet:
		return true
	default:
		return false
	}
}

// String returns the string representation of Location.
func (l Location) String() string {
	return string(l)
}

// ParseLocation returns the Location whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.30. The match is case-sensitive and
// input is not trimmed. For example, ParseLocation("Body") returns
// LocationBody, but ParseLocation("body") returns an error.
//
// ParseLocation returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the Location values. This includes an empty input.
func ParseLocation(input string) (Location, error) {
	return parseEnum[Location](input, "Location", "7.30")
}
