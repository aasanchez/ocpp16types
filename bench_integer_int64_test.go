//go:build !functional && !integration && !(386 || arm || mips || mipsle)

package ocpp16types_test

import (
	"math"
	"testing"

	st "github.com/evcorehq/ocpp16types"
)

// An int outside the signed 32-bit range exists only where int has 64
// bits, so this file does not build for the 32-bit GOARCH values.
const (
	outOfRangeBase   = math.MaxInt32 + 1
	outOfRangeModulo = 10
)

func BenchmarkNewInteger_OutOfRange(b *testing.B) {
	b.ReportAllocs()

	var offset int

	for b.Loop() {
		_, _ = st.NewInteger(outOfRangeBase + offset%outOfRangeModulo)

		offset++
	}
}
