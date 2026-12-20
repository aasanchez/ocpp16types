//go:build !functional && !integration

package ocpp16types_test

import (
	"testing"

	st "github.com/evcorehq/ocpp16types"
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
			checkRejected(t, decimal, err, isExpectedError)

			return
		}

		checkDecimalReadBack(t, text, decimal)
	})
}

// checkDecimalReadBack checks that the canonical text of decimal reads back
// as the same Decimal.
func checkDecimalReadBack(t *testing.T, text string, decimal st.Decimal) {
	t.Helper()

	again, err := st.NewDecimal(decimal.String())
	if err != nil {
		t.Fatalf("NewDecimal(%q) rejected its own String() %q: %v",
			text, decimal.String(), err)
	}

	if again != decimal {
		t.Fatalf("NewDecimal(%q) = %v, read back as %v",
			text, decimal, again)
	}
}
