package ocpp16types

import (
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ListVersionNumber)(nil)

const (
	// ListVersionUnsupported indicates the Charge Point does not support
	// Local Authorization Lists.
	ListVersionUnsupported = -1

	// ListVersionEmpty indicates the local authorization list is empty.
	ListVersionEmpty = 0
)

// ListVersionNumber represents the version number of the local authorization
// list as defined in OCPP 1.6.
//
// Special values:
//   - -1: The Charge Point does not support Local Authorization Lists
//   - 0: The local authorization list is empty
//   - >0: The version number of the local authorization list
type ListVersionNumber struct {
	value Integer
}

// NewListVersionNumber creates a new ListVersionNumber from an int value.
// Returns an error if the value is outside int32 range.
func NewListVersionNumber(value int) (ListVersionNumber, error) {
	integer, err := NewInteger(value)
	if err != nil {
		return ListVersionNumber{}, fmt.Errorf("NewListVersionNumber: %w", err)
	}

	return ListVersionNumber{value: integer}, nil
}

// Value returns the underlying int32 value of the ListVersionNumber.
func (listVersionNumber ListVersionNumber) Value() int32 {
	return listVersionNumber.value.Value()
}

// IsUnsupported returns true if the Charge Point does not support
// Local Authorization Lists.
func (listVersionNumber ListVersionNumber) IsUnsupported() bool {
	return listVersionNumber.value.Value() == ListVersionUnsupported
}

// IsEmpty returns true if the local authorization list is empty.
func (listVersionNumber ListVersionNumber) IsEmpty() bool {
	return listVersionNumber.value.Value() == ListVersionEmpty
}

// String returns the string representation of the ListVersionNumber.
func (listVersionNumber ListVersionNumber) String() string {
	return listVersionNumber.value.String()
}
