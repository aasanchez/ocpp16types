//go:build fuzz

package testsfuzz

import (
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
			t.Fatalf(
				"NewDecimal(%q) rejected its own String() %q: %v",
				text,
				decimal.String(),
				err,
			)
		}

		if again != decimal {
			t.Fatalf(
				"NewDecimal(%q) = %v, read back as %v",
				text,
				decimal,
				again,
			)
		}
	})
}
