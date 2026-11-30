package ocpp16types

import (
	"errors"
	"strings"
	"testing"
)

// testDecimalHugeZeros makes a Decimal larger than the float64 range.
const testDecimalHugeZeros = 400

func TestNewDecimal_Valid(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input          string
		want           string
		fractionDigits int
	}{
		"integer": {input: "32", want: "32", fractionDigits: 0},
		"one fraction digit": {
			input:          "8.1",
			want:           "8.1",
			fractionDigits: 1,
		},
		"two fraction digits": {
			input:          "8.15",
			want:           "8.15",
			fractionDigits: 2,
		},
		"trailing zeros": {
			input:          "8.10",
			want:           "8.1",
			fractionDigits: 1,
		},
		"only zero fraction": {
			input:          "32.0",
			want:           "32",
			fractionDigits: 0,
		},
		"leading zeros": {
			input:          "007.5",
			want:           "7.5",
			fractionDigits: 1,
		},
		"negative": {
			input:          "-0.5",
			want:           "-0.5",
			fractionDigits: 1,
		},
		"plus sign":          {input: "+6", want: "6", fractionDigits: 0},
		"zero":               {input: "0", want: "0", fractionDigits: 0},
		"negative zero":      {input: "-0.0", want: "0", fractionDigits: 0},
		"no integer digits":  {input: ".5", want: "0.5", fractionDigits: 1},
		"no fraction digits": {input: "5.", want: "5", fractionDigits: 0},
		"more digits than float": {
			input:          "0.12345678901234567890",
			want:           "0.1234567890123456789",
			fractionDigits: 19,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			decimal, err := NewDecimal(test.input)
			if err != nil {
				t.Fatalf(errUnexpectedFmt, err)
			}

			if got := decimal.String(); got != test.want {
				t.Errorf(
					ErrorMethodMismatch,
					"Decimal.String()",
					got,
					test.want,
				)
			}

			if got := decimal.FractionDigits(); got != test.fractionDigits {
				t.Errorf(
					ErrorMethodMismatch,
					"Decimal.FractionDigits()",
					got,
					test.fractionDigits,
				)
			}
		})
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
		"1e3",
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
			if !errors.Is(err, ErrInvalidValue) {
				t.Errorf(
					"NewDecimal(%q) error = %v, want ErrInvalidValue",
					input,
					err,
				)
			}

			if decimal != (Decimal{}) {
				t.Errorf(
					"NewDecimal(%q) = %v, want zero value on error",
					input,
					decimal,
				)
			}
		})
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
		Field: "",
		Type:  "decimal",
		Value: "",
		Rule: "decimal notation: an optional sign, then digits with an " +
			"optional decimal point and at least one digit",
		Section: "",
		Err:     ErrEmptyValue,
	})
}

func TestNewDecimal_ErrorMessage(t *testing.T) {
	t.Parallel()

	_, err := NewDecimal("1e3")

	requireValidationError(t, err, ValidationError{
		Field: "",
		Type:  "decimal",
		Value: "1e3",
		Rule: "decimal notation: an optional sign, then digits with an " +
			"optional decimal point and at least one digit",
		Section: "",
		Err:     ErrInvalidValue,
	})
}

func TestDecimal_ZeroValue(t *testing.T) {
	t.Parallel()

	var decimal Decimal

	if got := decimal.String(); got != "0" {
		t.Errorf(ErrorMethodMismatch, "Decimal{}.String()", got, "0")
	}

	if got := decimal.FractionDigits(); got != 0 {
		t.Errorf(ErrorMethodMismatch, "Decimal{}.FractionDigits()", got, 0)
	}

	if got := float64Of(t, decimal); got != 0 {
		t.Errorf(ErrorMethodMismatch, "Decimal{}.Float64()", got, 0)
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

	canonical, err := NewDecimal("8.1")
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

		if got != 0 {
			t.Errorf(ErrorMethodMismatch, "Decimal.Float64()", got, 0)
		}
	}
}

func TestDecimal_Float64TooSmall(t *testing.T) {
	t.Parallel()

	decimal, err := NewDecimal(
		"0." + strings.Repeat("0", testDecimalHugeZeros) + "1",
	)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	_, err = decimal.Float64()
	if !errors.Is(err, ErrInvalidValue) {
		t.Errorf("Float64() error = %v, want %v", err, ErrInvalidValue)
	}

	var validationErr *ValidationError
	if !errors.As(err, &validationErr) || validationErr.Type != "decimal" {
		t.Errorf(
			"Float64() error = %v, want a *ValidationError for decimal",
			err,
		)
	}
}
