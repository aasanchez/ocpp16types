//go:build fuzz

package testsfuzz

import (
	"math"
	"testing"

	st "github.com/aasanchez/ocpp16types"
)

func FuzzChargingSchedulePeriod(f *testing.F) {
	f.Add(0, 32.0, false, 0)
	f.Add(0, 32.0, true, 1)
	f.Add(0, 32.0, true, 3)
	f.Add(0, 32.0, true, 0)
	f.Add(0, 32.0, true, 4)
	f.Add(0, 32.0, true, -1)
	f.Add(0, 32.0, true, math.MaxInt32)
	f.Add(-1, 0.0, false, 0)
	f.Add(65536, 0.0, false, 0)
	f.Add(math.MaxInt32+1, 0.0, false, 0)
	f.Add(0, -1.0, false, 0)
	f.Add(0, math.NaN(), false, 0)
	f.Add(0, math.Inf(1), false, 0)
	f.Add(0, 8.1, false, 0)
	f.Add(0, 8.15, false, 0)
	f.Add(0, 0.30000000000000004, false, 0)

	f.Fuzz(func(
		t *testing.T,
		startPeriod int,
		limit float64,
		hasPhases bool,
		phases int,
	) {
		input := st.ChargingSchedulePeriodInput{
			StartPeriod: startPeriod,
			Limit:       limit,
		}

		if hasPhases {
			input.NumberPhases = &phases
		}

		period, err := st.NewChargingSchedulePeriod(input)
		if err != nil {
			if !isExpectedError(err) {
				t.Fatalf(
					"unexpected error: %v",
					err,
				)
			}

			var zero st.ChargingSchedulePeriod
			if period != zero {
				t.Fatal(
					"expected zero on error",
				)
			}

			return
		}

		sp := int(period.StartPeriod().Value())
		if sp != startPeriod {
			t.Fatalf(
				"StartPeriod() = %d, want %d",
				sp, startPeriod,
			)
		}

		if math.IsNaN(limit) || math.IsInf(limit, 0) {
			t.Fatalf("accepted invalid Limit %f", limit)
		}

		if got, err := period.Limit().Float64(); err != nil || got != limit {
			t.Fatalf(
				"Limit() = %s, want %v",
				period.Limit(), limit,
			)
		}

		if period.Limit().FractionDigits() > 1 {
			t.Fatalf("accepted Limit %s with more than one fraction digit", period.Limit())
		}

		// OCPP 1.6 section 7.14 states no range for numberPhases, so
		// any accepted value must be returned unchanged.
		np := period.NumberPhases()
		if hasPhases && np == nil {
			t.Fatal("NumberPhases() = nil, want value")
		}

		if !hasPhases && np != nil {
			t.Fatalf("NumberPhases() = %v, want nil", np)
		}

		if hasPhases {
			got := int(np.Value())
			if got != phases {
				t.Fatalf(
					"NumberPhases() = %d, want %d",
					got, phases,
				)
			}
		}
	})
}
