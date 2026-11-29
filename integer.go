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
	// integerType is the spec name of the field type integer.
	integerType = "integer"
	// integerRule is the Rule of the *ValidationError for a value outside
	// the Integer range. Chapter 7 states no range, so this is a package
	// limit, and the rule names its source, the OCPP 1.6 SOAP schema.
	integerRule = "package limit: a signed 32-bit integer, -2147483648 to " +
		"2147483647 (xs:int in the OCPP 1.6 SOAP schema)"
)

// Integer represents the OCPP 1.6 field type integer.
//
// Chapter 7 of the OCPP 1.6 specification uses integer as the type of
// fields such as chargingProfileId and stackLevel (7.8), duration (7.13),
// startPeriod and numberPhases (7.14). Chapter 7 does not state a range for
// integer. The official OCPP 1.6 SOAP schema (WSDL) defines these fields as
// xs:int, a signed 32-bit integer. Integer follows that size: it stores the
// value as int32 and accepts -2147483648 to 2147483647.
//
// Integer itself allows negative values. A field with a stricter rule in
// the specification checks that rule where the field is built. For example,
// [NewChargingProfile] rejects a negative stackLevel, because 7.8 defines
// stackLevel as "integer >=0".
//
// Two Integer values are equal with == when they hold the same number.
//
// Spec: OCPP 1.6 Edition 2, chapter 7, field type integer (for example
// sections 7.8, 7.13 and 7.14). Chapter 7 has no section of its own for
// integer.
type Integer struct {
	value int32
}

// NewInteger creates a new [Integer] from an int. Chapter 7 states no range
// for integer (see sections 7.8, 7.13 and 7.14), so the only check is the
// int32 size of the WSDL xs:int.
//
// It returns a [*ValidationError] that wraps [ErrInvalidValue] if:
//   - the value is outside the signed 32-bit range (-2147483648 to
//     2147483647) of the WSDL xs:int.
//
// The check prevents a value of type int from wrapping around silently
// when it is stored as int32.
//
// On a 32-bit platform (GOARCH=386 or arm), int has 32 bits, so every int
// is in range and NewInteger never returns an error. A value of type int64,
// for example from JSON or a database, can then be cut when you convert it
// to int. Check its range before the conversion, for example with
// math.MinInt32 and math.MaxInt32. Value returns an int32; pass it back
// with NewInteger(int(n.Value())).
func NewInteger(value int) (Integer, error) {
	if value < integerMin || value > integerMax {
		return Integer{}, invalidValue(
			"",
			integerType,
			strconv.Itoa(value),
			integerRule,
			"",
		)
	}

	return Integer{value: int32(value)}, nil
}

// Value returns the underlying int32 value of the [Integer].
func (i Integer) Value() int32 {
	return i.value
}

// String implements the [fmt.Stringer] interface, returning the decimal string
// representation of the integer value.
func (i Integer) String() string {
	return strconv.FormatInt(int64(i.value), decimalBase)
}
