package ocpp16types

import (
	"fmt"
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
	// float64Zero is the float64 value 0.
	float64Zero = 0.0
	// decimalType is the spec name of the field type decimal.
	decimalType = "decimal"
	// decimalRule is the rule that the text given to NewDecimal must
	// follow.
	decimalRule = "decimal notation: an optional sign, then digits with " +
		"an optional decimal point and at least one digit"
)

// Decimal represents a value of the OCPP 1.6 field type "decimal".
//
// The spec uses decimal for the fields minChargingRate of [ChargingSchedule]
// (section 7.13) and limit of [ChargingSchedulePeriod] (section 7.14). The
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

// NewDecimal creates a [Decimal] from its text in decimal notation, for
// example "8.1", "-0.5" or "32". The text has an optional sign ("+" or
// "-"), then digits with an optional decimal point. It must hold at least
// one digit, before or after the point, so "5." and ".5" are valid, as in
// the lexical form of XML Schema xs:decimal. Exponents ("1e3"), spaces, NaN
// and infinity are not decimal notation.
//
// Build a Decimal from the text of the value as it was sent, so that no
// digit is lost. For a float64 that your application computed, format it
// first, for example with strconv.FormatFloat(value, 'f', -1, 64).
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if the text is empty.
//   - [ErrInvalidValue] if the text is not decimal notation, as described
//     above.
//
// The error has an empty Section, because no section of chapter 7 defines
// the notation of decimal, and its Rule starts with "decimal notation: ".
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

// parseDecimal reads decimal notation and returns the canonical [Decimal].
// It reports false if the text is not decimal notation.
func parseDecimal(text string) (Decimal, bool) {
	unsigned, negative := cutSign(text)

	integerPart, fractionPart, _ := strings.Cut(unsigned, decimalPoint)

	if integerPart == "" && fractionPart == "" {
		return Decimal{value: ""}, false
	}

	if !isDigits(integerPart) || !isDigits(fractionPart) {
		return Decimal{value: ""}, false
	}

	canonical := canonicalUnsigned(integerPart, fractionPart)
	if canonical == decimalZero {
		return Decimal{value: ""}, true
	}

	if negative {
		canonical = decimalMinus + canonical
	}

	return Decimal{value: canonical}, true
}

// cutSign returns text without its leading "-" or "+", and reports whether
// the sign was "-".
func cutSign(text string) (string, bool) {
	if unsigned, found := strings.CutPrefix(text, decimalMinus); found {
		return unsigned, true
	}

	unsigned, _ := strings.CutPrefix(text, decimalPlus)

	return unsigned, false
}

// canonicalUnsigned returns the digits without leading zeros in the integer
// part and trailing zeros in the fraction part, and with no decimal point
// when the fraction is zero. Zero is "0".
func canonicalUnsigned(integerPart, fractionPart string) string {
	integerPart = strings.TrimLeft(integerPart, decimalZero)
	fractionPart = strings.TrimRight(fractionPart, decimalZero)

	if integerPart == "" {
		integerPart = decimalZero
	}

	if fractionPart == "" {
		return integerPart
	}

	return integerPart + decimalPoint + fractionPart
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
func (d Decimal) FractionDigits() int {
	_, fraction, _ := strings.Cut(d.value, decimalPoint)

	return len(fraction)
}

// Float64 returns the float64 nearest to the value. A float64 cannot hold
// every decimal value exactly, so use String when the exact value matters.
//
// Float64 never changes the value silently. It returns a [*ValidationError]
// wrapping [ErrInvalidValue] when the value is outside the float64 range:
// too large (the result would be positive or negative infinity) or so close
// to zero that the result would be 0.
func (d Decimal) Float64() (float64, error) {
	value, err := strconv.ParseFloat(d.String(), float64BitSize)
	if err != nil || (value == float64Zero && d.value != "") {
		return float64Zero, invalidValue(
			"",
			decimalType,
			d.String(),
			"package limit: the value is outside the float64 range",
			"",
		)
	}

	return value, nil
}

// String implements the [fmt.Stringer] interface, returning the exact value
// in canonical decimal notation, for example "8.1", "-0.5" or "32".
func (d Decimal) String() string {
	if d.value == "" {
		return decimalZero
	}

	return d.value
}
