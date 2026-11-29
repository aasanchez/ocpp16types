//go:build fuzz

package testsfuzz

import (
	"testing"

	st "github.com/aasanchez/ocpp16types"
)

// asciiLower returns s with the letters A-Z changed to a-z and every other
// byte unchanged. It is the reference for CiString Equal (section 2.2:
// "Case Insensitive String. Only printable ASCII allowed").
func asciiLower(s string) string {
	const caseOffset = 'a' - 'A'

	out := []byte(s)
	for i, c := range out {
		if c >= 'A' && c <= 'Z' {
			out[i] = c + caseOffset
		}
	}

	return string(out)
}

func FuzzCiString20Equal(f *testing.F) {
	f.Add("", "")
	f.Add("RFID-ABC123", "rfid-abc123")
	f.Add("ABC", "ABD")
	f.Add("[", "{")
	f.Add("K", "K") // Kelvin sign: not ASCII, so the constructor rejects it.

	f.Fuzz(func(t *testing.T, left, right string) {
		a, errA := st.NewCiString20Type(left)
		b, errB := st.NewCiString20Type(right)

		if errA != nil || errB != nil {
			return
		}

		want := asciiLower(left) == asciiLower(right)

		if got := a.Equal(b); got != want {
			t.Fatalf("Equal(%q, %q) = %t, want %t", left, right, got, want)
		}

		if got := b.Equal(a); got != want {
			t.Fatalf("Equal(%q, %q) = %t, want %t", right, left, got, want)
		}

		same, err := st.NewCiString20Type(left)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if !a.Equal(same) {
			t.Fatalf("Equal(%q, %q) = false, want true", left, left)
		}
	})
}
