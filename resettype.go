package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ResetType("")

// ResetType represents the type of reset to perform on a Charge Point.
type ResetType string

// ResetType enumeration values as defined in OCPP 1.6.
const (
	// ResetTypeHard requests a hard reset.
	ResetTypeHard ResetType = "Hard"
	// ResetTypeSoft requests a soft reset.
	ResetTypeSoft ResetType = "Soft"
)

// IsValid checks if the ResetType value is valid per OCPP 1.6.
func (r ResetType) IsValid() bool {
	switch r {
	case ResetTypeHard, ResetTypeSoft:
		return true
	default:
		return false
	}
}

// String returns the string representation of ResetType.
func (r ResetType) String() string {
	return string(r)
}
