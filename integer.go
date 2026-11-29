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
	integerMin = math.MinInt32
	// integerMax is the maximum allowed value for Integer.
	integerMax = math.MaxInt32
)

// Integer represents an OCPP 1.6 integer value.
//
// OCPP 1.6 fields of type integer are 32-bit signed integers. Integer
// stores the value as int32 and accepts -2147483648 to 2147483647.
// Types that use Integer for a field with a narrower range, such as a
// non-negative transactionId or duration, check that range themselves.
type Integer struct {
	value int32
}

// NewInteger creates a new Integer from an int, validating range.
// Returns an error if the value is outside the int32 range.
func NewInteger(value int) (Integer, error) {
	if value < integerMin || value > integerMax {
		return Integer{}, fmt.Errorf(
			"NewInteger: "+ErrorFieldFormat,
			"value",
			fmt.Errorf(
				"%w: %d out of range (int32)",
				ErrInvalidValue,
				value,
			),
		)
	}

	return Integer{value: int32(value)}, nil
}

// newNonNegativeInteger creates an Integer from an int and returns an error
// if the value is negative. Use it for fields that do not allow negative
// values, such as transactionId, chargingProfileId and duration.
func newNonNegativeInteger(value int) (Integer, error) {
	if value < 0 {
		return Integer{}, fmt.Errorf("%w: %d is negative", ErrInvalidValue, value)
	}

	return NewInteger(value)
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
