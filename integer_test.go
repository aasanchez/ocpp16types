package ocpp16types

import (
	"errors"
	"math"
	"testing"
)

const (
	testIntValue        = 100
	testIntZero         = 0
	testIntUint16Max    = 65535
	testIntDaySeconds   = 86400
	testIntMax          = math.MaxUint32
	testIntOverflow     = math.MaxUint32 + 1
	errValueMismatchInt = "value mismatch: want %d, got %d"
)

func TestNewInteger(t *testing.T) {
	t.Parallel()

	input := testIntValue

	intVal, err := NewInteger(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if intVal.Value() != uint32(input) {
		t.Errorf(errValueMismatchInt, input, intVal.Value())
	}
}

func TestNewInteger_Zero(t *testing.T) {
	t.Parallel()

	input := testIntZero

	intVal, err := NewInteger(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if intVal.Value() != uint32(input) {
		t.Errorf(errValueMismatchInt, input, intVal.Value())
	}
}

func TestNewInteger_Max(t *testing.T) {
	t.Parallel()

	input := testIntMax

	intVal, err := NewInteger(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if intVal.Value() != uint32(input) {
		t.Errorf(errValueMismatchInt, input, intVal.Value())
	}
}

func TestNewInteger_Negative(t *testing.T) {
	t.Parallel()

	_, err := NewInteger(-1)
	if err == nil {
		t.Fatal("negative integer should return error, got nil")
	}

	if !errors.Is(err, ErrInvalidValue) {
		t.Errorf("expected ErrInvalidValue, got: %v", err)
	}
}

func TestNewInteger_Overflow(t *testing.T) {
	t.Parallel()

	_, err := NewInteger(testIntOverflow)
	if err == nil {
		t.Fatal("integer overflow should return error, got nil")
	}

	if !errors.Is(err, ErrInvalidValue) {
		t.Errorf("expected ErrInvalidValue, got: %v", err)
	}
}

func TestInteger_String(t *testing.T) {
	t.Parallel()

	input := testIntValue

	intVal, err := NewInteger(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	expected := "100"
	output := intVal.String()

	if output != expected {
		t.Errorf("value mismatch: want %q, got %q", expected, output)
	}
}

func TestNewInteger_AboveUint16(t *testing.T) {
	t.Parallel()

	for _, input := range []int{testIntUint16Max + 1, testIntDaySeconds} {
		intVal, err := NewInteger(input)
		if err != nil {
			t.Fatalf(errUnexpectedFmt, err)
		}

		if int(intVal.Value()) != input {
			t.Errorf(errValueMismatchInt, input, intVal.Value())
		}
	}
}

func TestInteger_String_Max(t *testing.T) {
	t.Parallel()

	intVal, err := NewInteger(testIntMax)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	expected := "4294967295"
	output := intVal.String()

	if output != expected {
		t.Errorf("value mismatch: want %q, got %q", expected, output)
	}
}
