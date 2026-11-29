//go:build fuzz

package testsfuzz

import (
	"math"
	"testing"

	st "github.com/aasanchez/ocpp16types"
)

func FuzzDecimal(f *testing.F) {
	f.Add("0")
	f.Add("8.1")
	f.Add("8.10")
	f.Add("-0.5")
	f.Add("+6")
	f.Add(".5")
	f.Add("5.")
	f.Add("")
	f.Add("-")
	f.Add("1e3")
	f.Add("NaN")

	f.Fuzz(func(t *testing.T, text string) {
		decimal, err := st.NewDecimal(text)
		if err != nil {
			if !isExpectedError(err) {
				t.Fatalf("unexpected error: %v", err)
			}

			var zero st.Decimal
			if decimal != zero {
				t.Fatal("expected zero value on error")
			}

			return
		}

		// The canonical text must read back as the same Decimal.
		again, err := st.NewDecimal(decimal.String())
		if err != nil {
			t.Fatalf("NewDecimal(%q) rejected its own String() %q: %v", text, decimal.String(), err)
		}

		if again != decimal {
			t.Fatalf("NewDecimal(%q) = %v, read back as %v", text, decimal, again)
		}
	})
}

func FuzzDecimalFromFloat64(f *testing.F) {
	f.Add(0.0)
	f.Add(8.1)
	f.Add(-0.5)
	f.Add(0.30000000000000004)
	f.Add(1e21)
	f.Add(1e-7)
	f.Add(math.MaxFloat64)
	f.Add(math.SmallestNonzeroFloat64)
	f.Add(math.NaN())
	f.Add(math.Inf(1))

	f.Fuzz(func(t *testing.T, value float64) {
		decimal, err := st.NewDecimalFromFloat64(value)
		if err != nil {
			if !isExpectedError(err) {
				t.Fatalf("unexpected error: %v", err)
			}

			if !math.IsNaN(value) && !math.IsInf(value, 0) {
				t.Fatalf("NewDecimalFromFloat64(%v) rejected a finite value: %v", value, err)
			}

			return
		}

		got, err := decimal.Float64()
		if err != nil {
			t.Fatalf("NewDecimalFromFloat64(%v).Float64() error = %v", value, err)
		}

		if err == nil && got != value {
			t.Fatalf("NewDecimalFromFloat64(%v).Float64() = %v", value, got)
		}
	})
}
