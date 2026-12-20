//go:build !functional && !integration

package ocpp16types_test

import (
	"errors"
	"testing"

	st "github.com/evcorehq/ocpp16types"
)

const (
	// maxFuzzStringLen is the longest input that a fuzz test checks.
	maxFuzzStringLen = 10000
	// skipLargeInput is the reason a fuzz test gives when it skips an
	// input longer than maxFuzzStringLen.
	skipLargeInput = "input too large"
	// unexpectedErrorFormat is the message for an error of the wrong kind.
	unexpectedErrorFormat = "unexpected error: %v"
	// zeroOnErrorMessage is the message for a constructor that returned an
	// error with a value that is not the zero value.
	zeroOnErrorMessage = "expected zero value on error"
	// seedZero is the integer seed 0.
	seedZero = 0
	// seedOne is the integer seed 1.
	seedOne = 1
	// seedMinusOne is the integer seed -1.
	seedMinusOne = -1
)

func isExpectedError(err error) bool {
	return errors.Is(err, st.ErrEmptyValue) ||
		errors.Is(err, st.ErrInvalidValue)
}

// isCiStringError reports whether err is a valid CiString failure. A CiString
// has only a maximum length (errata 3.58 to 3.62), so an empty value is valid
// and the constructors never return ErrEmptyValue.
func isCiStringError(err error) bool {
	return errors.Is(err, st.ErrInvalidValue) &&
		!errors.Is(err, st.ErrEmptyValue)
}

// checkRejected fails t unless isExpected reports true for err and value is
// the zero value of T: a constructor that returns an error returns the zero
// value with it.
func checkRejected[T comparable](
	t *testing.T,
	value T,
	err error,
	isExpected func(error) bool,
) {
	t.Helper()

	if !isExpected(err) {
		t.Fatalf(unexpectedErrorFormat, err)
	}

	var zero T
	if value != zero {
		t.Fatal(zeroOnErrorMessage)
	}
}

// skipLarge skips the fuzz input when it is longer than maxFuzzStringLen.
func skipLarge(t *testing.T, input string) {
	t.Helper()

	if len(input) > maxFuzzStringLen {
		t.Skip(skipLargeInput)
	}
}
