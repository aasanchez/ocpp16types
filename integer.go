package ocpp16types

import (
	"fmt"
	"math"
	"strconv"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*Integer)(nil)

const (
	// decimalBase is the base-10 radix for string formatting.
	decimalBase = 10
	// integerMin is the minimum allowed value for Integer.
	integerMin = 0
	// integerMax is the maximum allowed value for Integer.
	integerMax = math.MaxUint32
)

// Integer represents an OCPP 1.6 non-negative integer value.
//
// Integer stores the value as uint32 and accepts 0 to 4294967295. None of
// the OCPP 1.6 fields that use Integer, such as transactionId,
// chargingProfileId, duration and startPeriod, allow negative values.
type Integer struct {
	value uint32
}

// NewInteger creates a new Integer from an int, validating range.
// Returns an error if the value is negative or greater than 4294967295.
func NewInteger(value int) (Integer, error) {
	if value < integerMin || value > integerMax {
		return Integer{}, fmt.Errorf(
			"NewInteger: "+ErrorFieldFormat,
			"value",
			fmt.Errorf(
				"%w: %d out of range (0-%d)",
				ErrInvalidValue,
				value,
				integerMax,
			),
		)
	}

	return Integer{value: uint32(value)}, nil
}

// Value returns the underlying uint32 value of the Integer.
func (integer Integer) Value() uint32 {
	return integer.value
}

// String implements the fmt.Stringer interface, returning the decimal string
// representation of the integer value.
func (integer Integer) String() string {
	return strconv.FormatUint(uint64(integer.value), decimalBase)
}
