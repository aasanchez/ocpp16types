package ocpp16types

import (
	"strings"
	"testing"
)

const errMsgEqualMismatch = "Equal(%q, %q) = %t, want %t"

// equalCase is one input pair for the CiString Equal tests.
type equalCase struct {
	name  string
	left  string
	right string
	want  bool
}

// equalCases returns the input pairs shared by every CiString type. Section
// 2.2 defines CiString as "Case Insensitive String", so only the case of the
// letters A-Z and a-z is ignored.
func equalCases() []equalCase {
	return []equalCase{
		{
			name:  "same value",
			left:  "RFID-ABC123",
			right: "RFID-ABC123",
			want:  true,
		},
		{
			name:  "upper and lower case",
			left:  "RFID-ABC123",
			right: "rfid-abc123",
			want:  true,
		},
		{
			name:  "mixed case",
			left:  "RfId-AbC123",
			right: "rFiD-aBc123",
			want:  true,
		},
		{name: "both empty", left: "", right: "", want: true},
		{name: "empty and not empty", left: "", right: "A", want: false},
		{
			name:  "different value",
			left:  "RFID-ABC123",
			right: "RFID-ABC124",
			want:  false,
		},
		{name: "different length", left: "ABC", right: "ABCD", want: false},
		{
			name:  "leading space is significant",
			left:  " ABC",
			right: "ABC",
			want:  false,
		},
		// '[' (91) and '{' (123) differ by 32, like 'A' and 'a', but they are
		// not letters, so they are not the same character.
		{name: "punctuation is not folded", left: "[", right: "{", want: false},
		{name: "digit and letter", left: "0", right: "O", want: false},
	}
}

// checkEqual runs every equalCase through newFn and equalFn, and checks that
// Equal is symmetric.
func checkEqual[T any](
	t *testing.T,
	newFn func(string) (T, error),
	equalFn func(T, T) bool,
) {
	t.Helper()

	for _, test := range equalCases() {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			left, err := newFn(test.left)
			if err != nil {
				t.Fatalf(errUnexpectedFmt, err)
			}

			right, err := newFn(test.right)
			if err != nil {
				t.Fatalf(errUnexpectedFmt, err)
			}

			if got := equalFn(left, right); got != test.want {
				t.Errorf(
					errMsgEqualMismatch,
					test.left,
					test.right,
					got,
					test.want,
				)
			}

			if got := equalFn(right, left); got != test.want {
				t.Errorf(
					errMsgEqualMismatch,
					test.right,
					test.left,
					got,
					test.want,
				)
			}
		})
	}
}

func TestCiString20Type_Equal(t *testing.T) {
	t.Parallel()

	checkEqual(t, NewCiString20Type, CiString20Type.Equal)
}

func TestCiString25Type_Equal(t *testing.T) {
	t.Parallel()

	checkEqual(t, NewCiString25Type, CiString25Type.Equal)
}

func TestCiString50Type_Equal(t *testing.T) {
	t.Parallel()

	checkEqual(t, NewCiString50Type, CiString50Type.Equal)
}

func TestCiString255Type_Equal(t *testing.T) {
	t.Parallel()

	checkEqual(t, NewCiString255Type, CiString255Type.Equal)
}

func TestCiString500Type_Equal(t *testing.T) {
	t.Parallel()

	checkEqual(t, NewCiString500Type, CiString500Type.Equal)
}

func TestIdToken_Equal(t *testing.T) {
	t.Parallel()

	newIdToken := func(value string) (IdToken, error) {
		cis, err := NewCiString20Type(value)

		return NewIdToken(cis), err
	}

	checkEqual(t, newIdToken, IdToken.Equal)
}

func TestCiString20Type_Equal_ZeroValue(t *testing.T) {
	t.Parallel()

	empty, err := NewCiString20Type(emptyString)
	if err != nil {
		t.Fatalf(errMsgEmptyUnexpected, err)
	}

	var zero CiString20Type
	if !zero.Equal(empty) {
		t.Error("zero CiString20Type should equal an empty CiString20Type")
	}
}

func TestCiString500Type_Equal_MaxLength(t *testing.T) {
	t.Parallel()

	upper, err := NewCiString500Type(strings.Repeat("A", ciString500MaxLen))
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	lower, err := NewCiString500Type(strings.Repeat("a", ciString500MaxLen))
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if !upper.Equal(lower) {
		t.Error("500 x 'A' should equal 500 x 'a'")
	}
}

// TestCiString20Type_Equal_KeepsCase checks that Equal does not change the
// stored value, and that == still compares case-sensitively.
func TestCiString20Type_Equal_KeepsCase(t *testing.T) {
	t.Parallel()

	upper, err := NewCiString20Type("ABC")
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	lower, err := NewCiString20Type("abc")
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if !upper.Equal(lower) {
		t.Fatal(`Equal("ABC", "abc") = false, want true`)
	}

	if upper == lower {
		t.Error(`"ABC" == "abc" = true, want false: == is case-sensitive`)
	}

	if upper.Value() != "ABC" || lower.Value() != "abc" {
		t.Errorf(
			"Equal changed the values: %q, %q",
			upper.Value(),
			lower.Value(),
		)
	}
}
