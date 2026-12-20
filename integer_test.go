//go:build !functional && !integration

package ocpp16types

import (
	"math"
	"testing"
)

const (
	testIntValue        = 100
	testIntZero         = 0
	testIntNegative     = -1
	testIntUint16Max    = 65535
	testIntAboveUint16  = testIntUint16Max + 1
	testIntDaySeconds   = 86400
	testIntMax          = math.MaxInt32
	testIntMin          = math.MinInt32
	errValueMismatchInt = "value mismatch: want %d, got %d"
)

func TestNewInteger_Valid(t *testing.T) {
	t.Parallel()

	inputs := map[string]int{
		"value":         testIntValue,
		"zero":          testIntZero,
		"negative":      testIntNegative,
		"above uint16":  testIntAboveUint16,
		"day seconds":   testIntDaySeconds,
		"int32 maximum": testIntMax,
		"int32 minimum": testIntMin,
	}

	for name, input := range inputs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			intVal := mustInteger(t, input)

			if int(intVal.Value()) != input {
				t.Errorf(errValueMismatchInt, input, intVal.Value())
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
