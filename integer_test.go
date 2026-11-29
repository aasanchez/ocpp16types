package ocpp16types

import (
	"errors"
	"math"
	"testing"
)

const (
	testIntValue        = 100
	testIntZero         = 0
	testIntNegative     = -1
	testIntUint16Max    = 65535
	testIntDaySeconds   = 86400
	testIntMax          = math.MaxInt32
	testIntMin          = math.MinInt32
	testIntOverflow     = math.MaxInt32 + 1
	testIntUnderflow    = math.MinInt32 - 1
	errValueMismatchInt = "value mismatch: want %d, got %d"
)

func TestNewInteger_Valid(t *testing.T) {
	t.Parallel()

	inputs := map[string]int{
		"value":         testIntValue,
		"zero":          testIntZero,
		"negative":      testIntNegative,
		"above uint16":  testIntUint16Max + 1,
		"day seconds":   testIntDaySeconds,
		"int32 maximum": testIntMax,
		"int32 minimum": testIntMin,
	}

	for name, input := range inputs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			intVal, err := NewInteger(input)
			if err != nil {
				t.Fatalf(errUnexpectedFmt, err)
			}

			if int(intVal.Value()) != input {
				t.Errorf(errValueMismatchInt, input, intVal.Value())
			}
		})
	}
}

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

func TestInteger_String(t *testing.T) {
	t.Parallel()

	expected := map[int]string{
		testIntValue:    "100",
		testIntNegative: "-1",
		testIntMax:      "2147483647",
		testIntMin:      "-2147483648",
	}

	for input, want := range expected {
		intVal, err := NewInteger(input)
		if err != nil {
			t.Fatalf(errUnexpectedFmt, err)
		}

		if got := intVal.String(); got != want {
			t.Errorf("value mismatch: want %q, got %q", want, got)
		}
	}
}
