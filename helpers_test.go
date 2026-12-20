//go:build !functional && !integration

package ocpp16types

import "testing"

// Format strings for test failure messages. They are defined in a _test.go
// file so that they are not part of the public API.
const (
	// ErrorWantContains is used in tests to verify error messages contain
	// expected substrings. The first parameter is the actual error, and the
	// second parameter is the expected substring.
	ErrorWantContains = "error = %v, want error containing '%s'"

	// ErrorWantNil is used in tests when an error was expected but nil was
	// returned. Parameter: description of the condition that should have
	// caused an error.
	ErrorWantNil = "error = nil, want error for %s"

	// ErrorWantNonNil is used in tests when a value was expected but nil was
	// returned. Parameter: field name that should have been non-nil.
	ErrorWantNonNil = "%s = nil, want non-nil"

	// ErrorMethodMismatch is used in tests to format method return value
	// comparison failures. The first parameter is the type/method name,
	// the second parameter is the actual value, and the third parameter
	// is the expected value.
	ErrorMethodMismatch = "%s = %v, want %v"

	// ErrorIsValidTrue is used in tests when IsValid() returned true but
	// false was expected. Parameter: the type name and value tested.
	ErrorIsValidTrue = "%s.IsValid() = true, want false"

	// ErrorIsValidFalse is used in tests when IsValid() returned false but
	// true was expected. Parameter: the type name and value tested.
	ErrorIsValidFalse = "%s.IsValid() = false, want true"
)

// requireValidationError checks that err holds exactly one
// *ValidationError and that it equals want.
func requireValidationError(t *testing.T, err error, want ValidationError) {
	t.Helper()

	found := ValidationErrors(err)
	if len(found) != oneItem {
		t.Fatalf("ValidationErrors(%v) has %d errors, want 1", err, len(found))
	}

	if *found[firstIndex] != want {
		t.Errorf("ValidationError = %#v, want %#v", *found[firstIndex], want)
	}
}

// float64Of returns decimal.Float64() and fails the test if Float64
// reports an error.
func float64Of(t *testing.T, decimal Decimal) float64 {
	t.Helper()

	value, err := decimal.Float64()
	if err != nil {
		t.Fatalf("Decimal.Float64() error = %v, want nil", err)
	}

	return value
}
