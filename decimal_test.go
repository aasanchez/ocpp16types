//go:build !functional && !integration

package ocpp16types

import (
	"errors"
	"strings"
	"testing"
)

const (
	// testDecimalHugeZeros makes a Decimal larger than the float64 range.
	testDecimalHugeZeros = 400
	// testLimitText is a limit with one fraction digit (section 7.14).
	testLimitText = "8.1"
	// testTwoDigitsText is a limit with two fraction digits.
	testTwoDigitsText = "8.15"
	// testNegativeText is a negative decimal.
	testNegativeText = "-0.5"
	// testIntegerText is a decimal with no fraction.
	testIntegerText = "32"
	// testZeroText is the canonical text of the decimal 0.
	testZeroText = "0"
	// testExponentText is a number in exponent notation, which the decimal
	// notation does not allow.
	testExponentText = "1e3"
	// noFraction, oneFraction and twoFractions are counts of fraction
	// digits.
	noFraction   = 0
	oneFraction  = 1
	twoFractions = 2
	// manyFractions is the number of fraction digits of a Decimal with
	// more digits than a float64 holds.
	manyFractions = 19
)

func TestNewDecimal_Valid(t *testing.T) {
	t.Parallel()

	for name, test := range decimalValidCases() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			decimal, err := NewDecimal(test.input)
			if err != nil {
				t.Fatalf(errUnexpectedFmt, err)
			}

			checkDecimal(t, decimal, test.want, test.fractionDigits)
		})
	}
}

// decimalCase is a valid decimal text, its canonical text and its number
// of fraction digits.
type decimalCase struct {
	input          string
	want           string
	fractionDigits int
}

// decimalValidCases returns the cases of TestNewDecimal_Valid.
//
//nolint:funlen // A table of test cases.
func decimalValidCases() map[string]decimalCase {
	return map[string]decimalCase{
		"integer": {
			input:          testIntegerText,
			want:           testIntegerText,
			fractionDigits: noFraction,
		},
		"one fraction digit": {
			input:          testLimitText,
			want:           testLimitText,
			fractionDigits: oneFraction,
		},
		"two fraction digits": {
			input:          testTwoDigitsText,
			want:           testTwoDigitsText,
			fractionDigits: twoFractions,
		},
		"trailing zeros": {
			input:          "8.10",
			want:           testLimitText,
			fractionDigits: oneFraction,
		},
		"only zero fraction": {
			input:          "32.0",
			want:           testIntegerText,
			fractionDigits: noFraction,
		},
		"leading zeros": {
			input:          "007.5",
			want:           "7.5",
			fractionDigits: oneFraction,
		},
		"negative": {
			input:          testNegativeText,
			want:           testNegativeText,
			fractionDigits: oneFraction,
		},
		"plus sign": {
			input:          "+6",
			want:           "6",
			fractionDigits: noFraction,
		},
		"zero": {
			input:          testZeroText,
			want:           testZeroText,
			fractionDigits: noFraction,
		},
		"negative zero": {
			input:          "-0.0",
			want:           testZeroText,
			fractionDigits: noFraction,
		},
		"no integer digits": {
			input:          ".5",
			want:           "0.5",
			fractionDigits: oneFraction,
		},
		"no fraction digits": {
			input:          "5.",
			want:           "5",
			fractionDigits: noFraction,
		},
		"more digits than float": {
			input:          "0.12345678901234567890",
			want:           "0.1234567890123456789",
			fractionDigits: manyFractions,
		},
	}
}

// checkDecimal fails the test unless decimal prints as want and has
// fractionDigits fraction digits.
func checkDecimal(
	t *testing.T,
	decimal Decimal,
	want string,
	fractionDigits int,
) {
	t.Helper()

	if got := decimal.String(); got != want {
		t.Errorf(ErrorMethodMismatch, "Decimal.String()", got, want)
	}

	if got := decimal.FractionDigits(); got != fractionDigits {
		t.Errorf(ErrorMethodMismatch, "Decimal.FractionDigits()", got,
			fractionDigits)
	}
}

func TestNewDecimal_Invalid(t *testing.T) {
	t.Parallel()

	tests := []string{
		"-",
		"+",
		".",
		"-.",
		"abc",
		testExponentText,
		"1,5",
		" 1",
		"1 ",
		"1.2.3",
		"+-1",
		"--1",
		"NaN",
		"Inf",
		"0x10",
		"١", // ARABIC-INDIC DIGIT ONE
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			t.Parallel()

			decimal, err := NewDecimal(input)

			checkDecimalRejected(t, input, decimal, err)
		})
	}
}

// checkDecimalRejected fails the test unless NewDecimal rejected input with
// ErrInvalidValue and the zero value.
func checkDecimalRejected(
	t *testing.T,
	input string,
	decimal Decimal,
	err error,
) {
	t.Helper()

	if !errors.Is(err, ErrInvalidValue) {
		t.Errorf("NewDecimal(%q) error = %v, want ErrInvalidValue",
			input, err)
	}

	if decimal != (Decimal{}) {
		t.Errorf("NewDecimal(%q) = %v, want zero value on error",
			input, decimal)
	}
}

func TestNewDecimal_Empty(t *testing.T) {
	t.Parallel()

	decimal, err := NewDecimal("")
	if errors.Is(err, ErrInvalidValue) {
		t.Errorf("NewDecimal(\"\") error = %v, want no ErrInvalidValue", err)
	}

	if decimal != (Decimal{}) {
		t.Errorf("NewDecimal(\"\") = %v, want zero value on error", decimal)
	}

	requireValidationError(t, err, ValidationError{
		Field:   "",
		Type:    decimalType,
		Value:   "",
		Rule:    decimalRule,
		Section: "",
		Err:     ErrEmptyValue,
	})
}

func TestNewDecimal_ErrorMessage(t *testing.T) {
	t.Parallel()

	_, err := NewDecimal(testExponentText)

	requireValidationError(t, err, ValidationError{
		Field:   "",
		Type:    decimalType,
		Value:   testExponentText,
		Rule:    decimalRule,
		Section: "",
		Err:     ErrInvalidValue,
	})
}

func TestDecimal_ZeroValue(t *testing.T) {
	t.Parallel()

	var decimal Decimal

	if got := decimal.String(); got != testZeroText {
		t.Errorf(ErrorMethodMismatch, "Decimal{}.String()", got, testZeroText)
	}

	if got := decimal.FractionDigits(); got != noFraction {
		t.Errorf(ErrorMethodMismatch, "Decimal{}.FractionDigits()", got,
			noFraction)
	}

	if got := float64Of(t, decimal); got != float64Zero {
		t.Errorf(ErrorMethodMismatch, "Decimal{}.Float64()", got, float64Zero)
	}

	zero, err := NewDecimal("0.0")
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if zero != decimal {
		t.Errorf("NewDecimal(\"0.0\") = %#v, want the zero value", zero)
	}
}

func TestDecimal_Equal(t *testing.T) {
	t.Parallel()

	canonical, err := NewDecimal(testLimitText)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	padded, err := NewDecimal("+08.10")
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if canonical != padded {
		t.Errorf(
			"NewDecimal(\"8.1\") = %v, NewDecimal(\"+08.10\") = %v, want equal",
			canonical,
			padded,
		)
	}
}

func TestDecimal_Float64TooLarge(t *testing.T) {
	t.Parallel()

	for _, text := range []string{
		"1" + strings.Repeat("0", testDecimalHugeZeros),
		"-1" + strings.Repeat("0", testDecimalHugeZeros),
	} {
		decimal, err := NewDecimal(text)
		if err != nil {
			t.Fatalf(errUnexpectedFmt, err)
		}

		got, err := decimal.Float64()
		if !errors.Is(err, ErrInvalidValue) {
			t.Errorf("Float64() error = %v, want %v", err, ErrInvalidValue)
		}

		if got != float64Zero {
			t.Errorf(ErrorMethodMismatch, "Decimal.Float64()", got, float64Zero)
		}
	}
}

func TestDecimal_Float64TooSmall(t *testing.T) {
	t.Parallel()

	decimal, err := NewDecimal(
		"0." + strings.Repeat(testZeroText, testDecimalHugeZeros) + "1",
	)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	_, err = decimal.Float64()
	if !errors.Is(err, ErrInvalidValue) {
		t.Errorf("Float64() error = %v, want %v", err, ErrInvalidValue)
	}

	var validationErr *ValidationError
	if !errors.As(err, &validationErr) || validationErr.Type != decimalType {
		t.Errorf(
			"Float64() error = %v, want a *ValidationError for decimal",
			err,
		)
	}
}
