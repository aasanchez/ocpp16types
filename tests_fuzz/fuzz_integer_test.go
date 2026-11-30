//go:build fuzz

package testsfuzz

import (
	"math"
	"strconv"
	"testing"

	st "github.com/aasanchez/ocpp16types"
)

const int64Bits = 64

var (
	integerOverflow  int64 = math.MaxInt32 + 1
	integerUnderflow int64 = math.MinInt32 - 1
)

func FuzzInteger(f *testing.F) {
	f.Add(0)
	f.Add(-1)
	f.Add(1)
	f.Add(65535)
	f.Add(65536)
	f.Add(86400)
	f.Add(math.MaxInt32)
	f.Add(math.MinInt32)

	// An int outside the signed 32-bit range exists only where int has
	// 64 bits. The conversions take variables, so the file also compiles
	// for the 32-bit GOARCH values.
	if strconv.IntSize == int64Bits {
		f.Add(int(integerOverflow))
		f.Add(int(integerUnderflow))
	}
	f.Add(-100)

	f.Fuzz(func(t *testing.T, i int) {
		integer, err := st.NewInteger(i)
		if err != nil {
			if !isExpectedError(err) {
				t.Fatalf(
					"unexpected error: %v",
					err,
				)
			}

			var zero st.Integer
			if integer != zero {
				t.Fatal(
					"expected zero value on error",
				)
			}

			if i >= math.MinInt32 && i <= math.MaxInt32 {
				t.Fatalf(
					"NewInteger(%d) returned error for in-range value: %v",
					i,
					err,
				)
			}

			return
		}

		if i < math.MinInt32 || i > math.MaxInt32 {
			t.Fatalf("NewInteger(%d) accepted out-of-range value", i)
		}

		if int(integer.Value()) != i {
			t.Fatalf(
				"Value() = %d, want %d",
				integer.Value(),
				i,
			)
		}
	})
}
