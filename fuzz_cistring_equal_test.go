//go:build !functional && !integration

package ocpp16types_test

import (
	"testing"

	st "github.com/evcorehq/ocpp16types"
)

// asciiLower returns text with the letters A-Z changed to a-z and every
// other byte unchanged. It is the reference for CiString Equal (section 2.2:
// "Case Insensitive String. Only printable ASCII allowed").
func asciiLower(text string) string {
	const caseOffset = 'a' - 'A'

	out := []byte(text)
	for index, char := range out {
		if char >= 'A' && char <= 'Z' {
			out[index] = char + caseOffset
		}
	}

	return string(out)
}

func FuzzCiString20Equal(f *testing.F) {
	f.Add("", "")
	f.Add("RFID-ABC123", "rfid-abc123")
	f.Add("ABC", "ABD")
	f.Add("[", "{")
	f.Add("K", "K") // Kelvin sign: not ASCII, so the constructor rejects it.

	f.Fuzz(func(t *testing.T, left, right string) {
		leftValue, errLeft := st.NewCiString20Type(left)
		rightValue, errRight := st.NewCiString20Type(right)

		if errLeft != nil || errRight != nil {
			return
		}

		same, err := st.NewCiString20Type(left)
		if err != nil {
			t.Fatalf(unexpectedErrorFormat, err)
		}

		checkEqual(t, leftValue, rightValue, same)
	})
}

// checkEqual checks that Equal agrees with asciiLower in both directions,
// and that left equals same, a value built from the same text.
func checkEqual(t *testing.T, left, right, same st.CiString20Type) {
	t.Helper()

	want := asciiLower(left.Value()) == asciiLower(right.Value())

	got := left.Equal(right)
	if got != want {
		t.Fatalf("Equal(%q, %q) = %t, want %t", left, right, got, want)
	}

	got = right.Equal(left)
	if got != want {
		t.Fatalf("Equal(%q, %q) = %t, want %t", right, left, got, want)
	}

	if !left.Equal(same) {
		t.Fatalf("Equal(%q, %q) = false, want true", left, left)
	}
}
