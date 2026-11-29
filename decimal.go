package ocpp16types

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*Decimal)(nil)

const (
	// decimalZero is the text form of the zero value of Decimal.
	decimalZero = "0"
	// decimalPoint separates the integer digits from the fraction digits.
	decimalPoint = "."
	// decimalMinus is the sign of a negative Decimal.
	decimalMinus = "-"
	// decimalPlus is the optional sign of a positive Decimal.
	decimalPlus = "+"
	// float64BitSize is the bit size used to format float64 values.
	float64BitSize = 64
	// shortestPrecision asks strconv for the fewest digits that read back
	// as the same float64.
	shortestPrecision = -1
	// decimalType is the spec name of the field type decimal.
	decimalType = "decimal"
	// decimalRule is the rule that the text given to NewDecimal must
	// follow.
	decimalRule = "decimal notation: an optional sign, digits, and an " +
		"optional decimal point followed by digits"
)

// Decimal represents a value of the OCPP 1.6 field type "decimal".
//
// The spec uses decimal for the fields minChargingRate of ChargingSchedule
// (section 7.13) and limit of ChargingSchedulePeriod (section 7.14). The
// field type itself states no range and no precision. Rules such as
// "Accepts at most one digit fraction (e.g. 8.1)" belong to the field, so
// ChargingSchedule and ChargingSchedulePeriod check them, not Decimal.
//
// Decimal stores the exact base-10 value, not a binary float64. So 8.1
// stays 8.1, and the number of fraction digits is always exact. Decimal
// keeps the value in a canonical form: no leading zeros in the integer
// part, no trailing zeros in the fraction, and no minus sign on zero. Two
// Decimal values are equal with == when they hold the same number.
//
// The zero value of Decimal is the number 0.
//
// Spec: OCPP 1.6 Edition 2, chapter 7, field type decimal (sections 7.13
// and 7.14). Chapter 7 has no section of its own for decimal.
type Decimal struct {
	value string
}

// NewDecimal creates a Decimal from its text in decimal notation, for
// example "8.1", "-0.5" or "32". The text has an optional sign ("+" or
// "-"), digits, and an optional decimal point followed by digits. It must
// hold at least one digit. Exponents ("1e3"), spaces, NaN and infinity are
// not decimal notation.
//
// It returns a *ValidationError that wraps:
//   - ErrEmptyValue if the text is empty.
//   - ErrInvalidValue if the text is not decimal notation, as described
//     above.
//
// NewDecimal checks no range and no number of fraction digits, because the
// field type decimal states neither (sections 7.13 and 7.14).
func NewDecimal(value string) (Decimal, error) {
	if value == "" {
		return Decimal{}, emptyValue("", decimalType, decimalRule, "")
	}

	decimal, ok := parseDecimal(value)
	if !ok {
		return Decimal{}, invalidValue(
			"",
			decimalType,
			value,
			decimalRule,
			"",
		)
	}

	return decimal, nil
}

// NewDecimalFromFloat64 creates a Decimal from a float64. It uses the
// shortest decimal text that reads back as the same float64, so 8.1 becomes
// exactly 8.1 and not 8.0999999999999996447286321199499070644378662109375.
//
// A float64 that is the result of a calculation at run time can hold more
// digits than expected: the sum of the float64 values 0.1 and 0.2 becomes
// 0.30000000000000004.
//
// Do not use it for a value that arrives as text, such as the limit
// (7.14) or minChargingRate (7.13) of a message. Parsing that text to a
// float64 first can drop digits: 8.10000000000000001 becomes 8.1, which
// passes the rule "Accepts at most one digit fraction (e.g. 8.1)". Use
// NewDecimal on the text instead.
//
// It returns a *ValidationError that wraps ErrInvalidValue if:
//   - the value is NaN or infinite, because these are not numbers.
//
// Like NewDecimal, it checks no range and no number of fraction digits
// (sections 7.13 and 7.14).
func NewDecimalFromFloat64(value float64) (Decimal, error) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return Decimal{}, invalidValue(
			"",
			decimalType,
			strconv.FormatFloat(value, 'f', shortestPrecision, float64BitSize),
			"a finite number (NaN and infinity are not decimal numbers)",
			"",
		)
	}

	// The 'f' format of a finite float64 is always decimal notation.
	decimal, _ := parseDecimal(
		strconv.FormatFloat(value, 'f', shortestPrecision, float64BitSize),
	)

	return decimal, nil
}

// parseDecimal reads decimal notation and returns the canonical Decimal.
// It reports false if the text is not decimal notation.
func parseDecimal(text string) (Decimal, bool) {
	negative := false

	switch {
	case strings.HasPrefix(text, decimalMinus):
		negative = true
		text = text[len(decimalMinus):]
	case strings.HasPrefix(text, decimalPlus):
		text = text[len(decimalPlus):]
	}

	integerPart, fractionPart, _ := strings.Cut(text, decimalPoint)

	if integerPart == "" && fractionPart == "" {
		return Decimal{}, false
	}

	if !isDigits(integerPart) || !isDigits(fractionPart) {
		return Decimal{}, false
	}

	integerPart = strings.TrimLeft(integerPart, decimalZero)
	fractionPart = strings.TrimRight(fractionPart, decimalZero)

	if integerPart == "" {
		integerPart = decimalZero
	}

	canonical := integerPart
	if fractionPart != "" {
		canonical += decimalPoint + fractionPart
	}

	if canonical == decimalZero {
		return Decimal{}, true
	}

	if negative {
		canonical = decimalMinus + canonical
	}

	return Decimal{value: canonical}, true
}

// isDigits reports whether text holds only the ASCII digits 0 to 9. It
// returns true for an empty text.
func isDigits(text string) bool {
	for _, char := range text {
		if char < '0' || char > '9' {
			return false
		}
	}

	return true
}

// FractionDigits returns the number of digits after the decimal point,
// without trailing zeros. For example, 8.1 and 8.10 have 1 fraction digit,
// and 32 has 0.
func (decimal Decimal) FractionDigits() int {
	_, fraction, found := strings.Cut(decimal.value, decimalPoint)
	if !found {
		return 0
	}

	return len(fraction)
}

// Float64 returns the float64 nearest to the value. A float64 cannot hold
// every decimal value exactly, so use String when the exact value matters.
//
// Float64 never changes the value silently. It returns a *ValidationError
// wrapping ErrInvalidValue when the value is outside the float64 range:
// too large (the result would be positive or negative infinity) or so close
// to zero that the result would be 0.
func (decimal Decimal) Float64() (float64, error) {
	value, err := strconv.ParseFloat(decimal.String(), float64BitSize)
	if err != nil || (value == 0 && decimal.value != "") {
		return 0, invalidValue(
			"",
			decimalType,
			decimal.String(),
			"the value is outside the float64 range",
			"",
		)
	}

	return value, nil
}

// String implements the fmt.Stringer interface, returning the exact value
// in canonical decimal notation, for example "8.1", "-0.5" or "32".
func (decimal Decimal) String() string {
	if decimal.value == "" {
		return decimalZero
	}

	return decimal.value
}
