//go:build fuzz

package testsfuzz

import (
	"math"
	"testing"

	st "github.com/aasanchez/ocpp16types"
)

func FuzzInteger(f *testing.F) {
	f.Add(0)
	f.Add(-1)
	f.Add(1)
	f.Add(65535)
	f.Add(65536)
	f.Add(86400)
	f.Add(math.MaxInt32)
	f.Add(math.MaxInt32 + 1)
	f.Add(math.MinInt32)
	f.Add(math.MinInt32 - 1)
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
				t.Fatalf("NewInteger(%d) returned error for in-range value: %v", i, err)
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
