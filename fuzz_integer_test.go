//go:build !functional && !integration

package ocpp16types_test

import (
	"math"
	"strconv"
	"testing"

	st "github.com/evcorehq/ocpp16types"
)

const (
	int64Bits = 64
	// The seeds 65535, 65536 and 86400 are around the 16-bit limit and a
	// day in seconds.
	seedUint16Max   = math.MaxUint16
	seedUint16Limit = math.MaxUint16 + 1
	seedDay         = 86400
	seedNegative    = -100
	// integerOverflow and integerUnderflow are just outside the signed
	// 32-bit range of integer.
	integerOverflow  int64 = math.MaxInt32 + 1
	integerUnderflow int64 = math.MinInt32 - 1
)

func FuzzInteger(f *testing.F) {
	f.Add(seedZero)
	f.Add(seedMinusOne)
	f.Add(seedOne)
	f.Add(seedUint16Max)
	f.Add(seedUint16Limit)
	f.Add(seedDay)
	f.Add(math.MaxInt32)
	f.Add(math.MinInt32)

	// An int outside the signed 32-bit range exists only where int has
	// 64 bits. The conversions take variables, so the file also compiles
	// for the 32-bit GOARCH values.
	if strconv.IntSize == int64Bits {
		overflow, underflow := integerOverflow, integerUnderflow
		f.Add(int(overflow))
		f.Add(int(underflow))
	}

	f.Add(seedNegative)

	f.Fuzz(checkInteger)
}

// checkInteger checks that NewInteger accepts input exactly when it is in
// the signed 32-bit range, and keeps its value.
func checkInteger(t *testing.T, input int) {
	integer, err := st.NewInteger(input)
	inRange := input >= math.MinInt32 && input <= math.MaxInt32

	if err != nil {
		checkRejected(t, integer, err, isExpectedError)

		if inRange {
			t.Fatalf("NewInteger(%d) rejected an in-range value: %v",
				input, err)
		}

		return
	}

	if !inRange {
		t.Fatalf("NewInteger(%d) accepted out-of-range value", input)
	}

	if int(integer.Value()) != input {
		t.Fatalf("Value() = %d, want %d", integer.Value(), input)
	}
}
