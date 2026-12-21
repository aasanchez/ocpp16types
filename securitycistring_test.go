//go:build !functional && !integration

package ocpp16types

import (
	"errors"
	"strings"
	"testing"
)

// securityCiStringCase describes one CiString type of the Security
// Whitepaper for the shared tests below.
type securityCiStringCase struct {
	name    string
	maxLen  int
	rule    string
	section string
	build   func(string) (string, string, error)
}

// securityCiStringCases returns CiString40Type and CiString128Type. Each
// build function returns Value, String and the error of the constructor.
func securityCiStringCases() []securityCiStringCase {
	return []securityCiStringCase{
		{
			name:    "CiString40Type",
			maxLen:  ciString40Max,
			rule:    ciString40Rule,
			section: "Security 6.5",
			build: func(input string) (string, string, error) {
				value, err := NewCiString40Type(input)

				return value.Value(), value.String(), err
			},
		},
		{
			name:    "CiString128Type",
			maxLen:  ciString128Max,
			rule:    ciString128Rule,
			section: "Security 6.6",
			build: func(input string) (string, string, error) {
				value, err := NewCiString128Type(input)

				return value.Value(), value.String(), err
			},
		},
	}
}

func TestSecurityCiString_Valid(t *testing.T) {
	t.Parallel()

	for _, test := range securityCiStringCases() {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			checkSecurityCiStringValid(t, test, emptyString)
			checkSecurityCiStringValid(t, test, "FFF")
			checkSecurityCiStringValid(
				t, test, strings.Repeat(repeatCharA, test.maxLen),
			)
		})
	}
}

// checkSecurityCiStringValid checks that input builds with no error and
// that Value and String return it.
func checkSecurityCiStringValid(
	t *testing.T,
	test securityCiStringCase,
	input string,
) {
	t.Helper()

	value, text, err := test.build(input)
	if err != nil {
		t.Fatalf(errMsgUnexpectedError, len(input), err)
	}

	if value != input || text != input {
		t.Errorf(errMsgValueMismatch, input, value)
	}
}

func TestSecurityCiString_TooLong(t *testing.T) {
	t.Parallel()

	for _, test := range securityCiStringCases() {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			checkSecurityCiStringTooLong(t, test)
		})
	}
}

// checkSecurityCiStringTooLong checks the error for a value one character
// longer than the maximum: one ValidationError with the whitepaper rule
// and section.
func checkSecurityCiStringTooLong(t *testing.T, test securityCiStringCase) {
	t.Helper()

	input := strings.Repeat(repeatCharB, test.maxLen+oneItem)

	_, _, err := test.build(input)
	if !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidValue)
	}

	found := ValidationErrors(err)
	if len(found) != oneItem {
		t.Fatalf("got %d errors, want 1: %v", len(found), err)
	}

	got := found[firstIndex]
	if got.Type != test.name || got.Rule != test.rule ||
		got.Section != test.section || got.Value != input {
		t.Errorf(
			"error = {%q, %q, %q}, want {%q, %q, %q}",
			got.Type, got.Rule, got.Section,
			test.name, test.rule, test.section,
		)
	}

	if !strings.Contains(err.Error(), "OCPP 1.6 Security section") {
		t.Errorf("Error() = %q, want the Security section", err)
	}
}

// TestSecurityCiString_LengthInCharacters checks that the length rule
// counts characters, not bytes: maxLen two-byte characters break only the
// printable ASCII rule (OCPP 1.6 section 2.2), and one more character also
// breaks the length rule.
func TestSecurityCiString_LengthInCharacters(t *testing.T) {
	t.Parallel()

	for _, test := range securityCiStringCases() {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			_, _, err := test.build(strings.Repeat("é", test.maxLen))
			checkSections(t, err, printableASCIISection)

			_, _, err = test.build(strings.Repeat("é", test.maxLen+oneItem))
			checkSections(t, err, test.section, printableASCIISection)
		})
	}
}

// checkSections checks that err joins one ValidationError for each
// section in want, in order.
func checkSections(t *testing.T, err error, want ...string) {
	t.Helper()

	found := ValidationErrors(err)
	if len(found) != len(want) {
		t.Fatalf("got %d errors, want %d: %v", len(found), len(want), err)
	}

	for i, section := range want {
		if found[i].Section != section {
			t.Errorf(
				"error %d: Section = %q, want %q", i, found[i].Section, section,
			)
		}
	}
}

func TestCiString40Type_Equal(t *testing.T) {
	t.Parallel()

	checkEqual(t, NewCiString40Type, CiString40Type.Equal)
}

func TestCiString128Type_Equal(t *testing.T) {
	t.Parallel()

	checkEqual(t, NewCiString128Type, CiString128Type.Equal)
}
