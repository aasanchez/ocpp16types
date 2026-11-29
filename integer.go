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
	integerMax = math.MaxInt32
)

// Integer represents an OCPP 1.6 non-negative integer value.
//
// OCPP 1.6 fields of type integer, such as transactionId,
// chargingProfileId, duration and startPeriod, are 32-bit signed integers.
// Integer stores the value as int32 and accepts 0 to 2147483647, because
// none of the fields that use it allow negative values.
type Integer struct {
	value int32
}

// NewInteger creates a new Integer from an int, validating range.
// Returns an error if the value is negative or greater than 2147483647.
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

	return Integer{value: int32(value)}, nil
}

// Value returns the underlying int32 value of the Integer.
func (integer Integer) Value() int32 {
	return integer.value
}

// String implements the fmt.Stringer interface, returning the decimal string
// representation of the integer value.
func (integer Integer) String() string {
	return strconv.FormatInt(int64(integer.value), decimalBase)
}
