//go:build !functional && !integration

package ocpp16types_test

import (
	"strings"
	"testing"

	st "github.com/evcorehq/ocpp16types"
)

// The maximum lengths of the CiString types (sections 7.15 to 7.19).
const (
	ciString20Length  = 20
	ciString25Length  = 25
	ciString50Length  = 50
	ciString255Length = 255
	ciString500Length = 500
	// The maximum lengths of the Security Whitepaper CiString types
	// (sections 6.5 and 6.6).
	ciString40Length  = 40
	ciString128Length = 128
)

// The seeds that every CiString fuzz test starts from, with a string of the
// maximum length and one that is one character longer.
const (
	seedLetter      = "x"
	seedShort       = "a"
	seedWord        = "validstring"
	seedControlChar = "\x00hidden"
	seedInvalidUTF8 = "\xff\xfe"
)

// ciString is the method set that the CiString types share.
type ciString interface {
	comparable
	Value() string
	String() string
}

func FuzzCiString20(f *testing.F) {
	fuzzCiString(f, ciString20Length, st.NewCiString20Type)
}

func FuzzCiString25(f *testing.F) {
	fuzzCiString(f, ciString25Length, st.NewCiString25Type)
}

func FuzzCiString50(f *testing.F) {
	fuzzCiString(f, ciString50Length, st.NewCiString50Type)
}

func FuzzCiString255(f *testing.F) {
	fuzzCiString(f, ciString255Length, st.NewCiString255Type)
}

func FuzzCiString500(f *testing.F) {
	fuzzCiString(f, ciString500Length, st.NewCiString500Type)
}

func FuzzCiString40(f *testing.F) {
	fuzzCiString(f, ciString40Length, st.NewCiString40Type)
}

func FuzzCiString128(f *testing.F) {
	fuzzCiString(f, ciString128Length, st.NewCiString128Type)
}

// fuzzCiString fuzzes the constructor build of a CiString type whose
// maximum length is maxLength.
func fuzzCiString[T ciString](
	f *testing.F,
	maxLength int,
	build func(string) (T, error),
) {
	f.Helper()

	maxText := strings.Repeat(seedLetter, maxLength)

	f.Add("")
	f.Add(seedShort)
	f.Add(seedWord)
	f.Add(maxText)
	f.Add(maxText + seedLetter)
	f.Add(seedControlChar)
	f.Add(seedInvalidUTF8)

	f.Fuzz(func(t *testing.T, input string) {
		skipLarge(t, input)

		value, err := build(input)
		if err != nil {
			checkRejected(t, value, err, isCiStringError)

			return
		}

		if value.Value() != input {
			t.Fatalf("Value() = %q, want %q", value.Value(), input)
		}

		if value.String() != input {
			t.Fatalf("String() = %q, want %q", value.String(), input)
		}
	})
}
