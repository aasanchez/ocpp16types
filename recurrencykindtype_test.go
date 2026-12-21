//go:build !functional && !integration

package ocpp16types //nolint:dupl // Each enumeration test has the same layout.

import (
	"testing"
)

func TestRecurrencyKind_IsValid_Daily(t *testing.T) {
	t.Parallel()

	if !RecurrencyKindTypeDaily.IsValid() {
		t.Errorf(
			ErrorIsValidFalse,
			"RecurrencyKindTypeDaily",
		)
	}
}

func TestRecurrencyKind_IsValid_Weekly(t *testing.T) {
	t.Parallel()

	if !RecurrencyKindTypeWeekly.IsValid() {
		t.Errorf(
			ErrorIsValidFalse,
			"RecurrencyKindTypeWeekly",
		)
	}
}

func TestRecurrencyKind_IsValid_Empty(t *testing.T) {
	t.Parallel()

	s := RecurrencyKindType("")
	if s.IsValid() {
		t.Errorf(
			ErrorIsValidTrue,
			"RecurrencyKindType(\"\")",
		)
	}
}

func TestRecurrencyKind_IsValid_Unknown(t *testing.T) {
	t.Parallel()

	s := RecurrencyKindType("Unknown")
	if s.IsValid() {
		t.Errorf(
			ErrorIsValidTrue,
			"RecurrencyKindType(\"Unknown\")",
		)
	}
}

func TestRecurrencyKind_String(t *testing.T) {
	t.Parallel()

	got := RecurrencyKindTypeDaily.String()
	want := "Daily"

	if got != want {
		t.Errorf(
			ErrorMethodMismatch,
			"RecurrencyKindType.String()",
			got,
			want,
		)
	}
}
