//go:build !functional && !integration

package ocpp16types

import "testing"

// The tests in this file check the rules for == that doc.go states under
// "Comparing values".

func TestEquality_DateTimeSamePointInTime(t *testing.T) {
	t.Parallel()

	withOffset, err := NewDateTime("2024-01-15T15:30:00+05:00")
	if err != nil {
		t.Fatal(err)
	}

	inUTC, err := NewDateTime(testTimestamp)
	if err != nil {
		t.Fatal(err)
	}

	if withOffset != inUTC {
		t.Errorf("%v != %v, want ==", withOffset, inUTC)
	}
}

func TestEquality_DecimalSameNumber(t *testing.T) {
	t.Parallel()

	withZero, err := NewDecimal("8.10")
	if err != nil {
		t.Fatal(err)
	}

	canonical, err := NewDecimal("8.1")
	if err != nil {
		t.Fatal(err)
	}

	if withZero != canonical {
		t.Errorf("%v != %v, want ==", withZero, canonical)
	}
}

func TestEquality_CiStringCaseSensitive(t *testing.T) {
	t.Parallel()

	upper, err := NewCiString20Type("RFID-ABC123")
	if err != nil {
		t.Fatal(err)
	}

	lower, err := NewCiString20Type("rfid-abc123")
	if err != nil {
		t.Fatal(err)
	}

	if upper == lower {
		t.Errorf("%v == %v, want != (== is case-sensitive)", upper, lower)
	}

	if !upper.Equal(lower) {
		t.Errorf("%v.Equal(%v) = false, want true", upper, lower)
	}
}

func TestEquality_ClassWithOptionalFieldIsNotEqual(t *testing.T) {
	t.Parallel()

	expiry, err := NewDateTime("2026-12-31T23:59:59Z")
	if err != nil {
		t.Fatal(err)
	}

	fields := IdTagInfoFields{
		ExpiryDate:  &expiry,
		ParentIdTag: nil,
		Status:      AuthorizationStatusAccepted,
	}

	first, err := NewIdTagInfo(fields)
	if err != nil {
		t.Fatal(err)
	}

	second, err := NewIdTagInfo(fields)
	if err != nil {
		t.Fatal(err)
	}

	// Each value keeps a pointer to its own copy of expiryDate, so ==
	// compares two different pointers.
	if first == second {
		t.Errorf("%v == %v, want != (pointer fields)", first, second)
	}

	if *first.ExpiryDate() != *second.ExpiryDate() {
		t.Error("expiryDate differs, want the same value")
	}
}
