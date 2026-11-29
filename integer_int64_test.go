//go:build !(386 || arm || mips || mipsle)

package ocpp16types

import (
	"errors"
	"math"
	"testing"
)

// An int outside the signed 32-bit range exists only where int has 64
// bits, so this file does not build for the 32-bit GOARCH values.
const (
	testIntOverflow  = math.MaxInt32 + 1
	testIntUnderflow = math.MinInt32 - 1
)

func TestNewInteger_OutOfRange(t *testing.T) {
	t.Parallel()

	inputs := map[string]int{
		"overflow":  testIntOverflow,
		"underflow": testIntUnderflow,
	}

	for name, input := range inputs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			intVal, err := NewInteger(input)
			if err == nil {
				t.Fatalf("NewInteger(%d) should return error, got nil", input)
			}

			if !errors.Is(err, ErrInvalidValue) {
				t.Errorf("expected ErrInvalidValue, got: %v", err)
			}

			if intVal != (Integer{}) {
				t.Errorf("expected zero Integer on error, got %v", intVal)
			}
		})
	}
}

func TestNewInteger_OutOfRangeIsPackageLimit(t *testing.T) {
	t.Parallel()

	_, err := NewInteger(testIntOverflow)
	checkPackageLimit(t, "Integer out of range", err)
}
