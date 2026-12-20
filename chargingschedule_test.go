//go:build !functional && !integration

package ocpp16types

import "testing"

func TestNewChargingSchedule_AllFields(t *testing.T) {
	t.Parallel()

	duration := mustInteger(t, sampleTwoHours)
	start := mustDateTime(t, testTimestamp2025)
	rate := mustDecimal(t, "6.1")
	periods := []ChargingSchedulePeriod{
		mustPeriod(t, sampleZero, testLimitAmps),
		mustPeriod(t, sampleMinute, "32"),
	}
	fields := ChargingScheduleFields{
		Duration:               &duration,
		StartSchedule:          &start,
		ChargingRateUnit:       ChargingRateUnitTypeW,
		ChargingSchedulePeriod: periods,
		MinChargingRate:        &rate,
	}

	schedule, err := NewChargingSchedule(fields)
	if err != nil {
		t.Fatalf("NewChargingSchedule() error = %v", err)
	}

	// The schedule keeps its own copies of the caller's values.
	periods[firstIndex] = mustPeriod(t, sampleZero, "1")
	*fields.MinChargingRate = mustDecimal(t, "1")

	wantString(t, "Duration()", schedule.Duration().String(), "7200")
	wantString(
		t,
		"StartSchedule()",
		schedule.StartSchedule().String(),
		testTimestamp2025,
	)
	wantString(
		t,
		"ChargingRateUnit()",
		schedule.ChargingRateUnit().String(),
		"W",
	)
	wantString(
		t,
		"MinChargingRate()",
		schedule.MinChargingRate().String(),
		"6.1",
	)
	wantString(
		t,
		"ChargingSchedulePeriod()[0].Limit()",
		schedule.ChargingSchedulePeriod()[firstIndex].Limit().String(),
		"16",
	)
	wantString(
		t,
		"String()",
		schedule.String(),
		"ChargingSchedule{duration: 7200, "+
			"startSchedule: 2025-01-02T15:00:00Z, "+
			"chargingRateUnit: W, chargingSchedulePeriod: [2 items], "+
			"minChargingRate: 6.1}",
	)
}

func TestNewChargingSchedule_Minimal(t *testing.T) {
	t.Parallel()

	schedule := mustSchedule(t)

	if schedule.Duration() != nil || schedule.StartSchedule() != nil ||
		schedule.MinChargingRate() != nil {
		t.Errorf(
			"NewChargingSchedule() = %v, want no optional fields",
			schedule,
		)
	}

	wantString(
		t,
		"String()",
		schedule.String(),
		"ChargingSchedule{chargingRateUnit: A, chargingSchedulePeriod: [2 "+
			"items]}",
	)
}

func TestChargingSchedule_ZeroValuePeriods(t *testing.T) {
	t.Parallel()

	if got := (ChargingSchedule{}).ChargingSchedulePeriod(); got != nil {
		t.Errorf("ChargingSchedulePeriod() = %v, want nil", got)
	}
}

func TestNewChargingSchedule_Rules(t *testing.T) {
	t.Parallel()

	rate := mustDecimal(t, "0.25")

	_, err := NewChargingSchedule(ChargingScheduleFields{
		Duration:         nil,
		StartSchedule:    nil,
		ChargingRateUnit: "kW",
		ChargingSchedulePeriod: []ChargingSchedulePeriod{
			mustPeriod(t, sampleTenSeconds, testLimitAmps),
		},
		MinChargingRate: &rate,
	})

	assertFields(t, err, []string{
		fieldChargingRateUnit,
		"chargingSchedulePeriod[0].startPeriod",
		"minChargingRate",
	})
}

// TestNewChargingSchedule_MinChargingRateTextKeepsDigits checks that the
// one-digit rule of section 7.13 sees every digit of the wire text.
func TestNewChargingSchedule_MinChargingRateTextKeepsDigits(t *testing.T) {
	t.Parallel()

	const text = "6.10000000000000001"

	rate := mustDecimal(t, text)

	_, err := NewChargingSchedule(ChargingScheduleFields{
		Duration:         nil,
		StartSchedule:    nil,
		ChargingRateUnit: ChargingRateUnitTypeW,
		ChargingSchedulePeriod: []ChargingSchedulePeriod{
			mustPeriod(t, sampleZero, testLimitAmps),
		},
		MinChargingRate: &rate,
	})

	requireValidationError(t, err, ValidationError{
		Field:   "minChargingRate",
		Type:    decimalType,
		Value:   text,
		Rule:    "Accepts at most one digit fraction (e.g. 8.1)",
		Section: chargingScheduleSection,
		Err:     ErrInvalidValue,
	})
}

func TestNewChargingSchedule_FirstStartPeriod(t *testing.T) {
	t.Parallel()

	_, err := NewChargingSchedule(ChargingScheduleFields{
		Duration:         nil,
		StartSchedule:    nil,
		ChargingRateUnit: ChargingRateUnitTypeA,
		ChargingSchedulePeriod: []ChargingSchedulePeriod{
			mustPeriod(t, sampleTenSeconds, testLimitAmps),
		},
		MinChargingRate: nil,
	})

	requireValidationError(t, err, ValidationError{
		Field:   "chargingSchedulePeriod[0].startPeriod",
		Type:    integerType,
		Value:   "10",
		Rule:    firstStartPeriodRule,
		Section: chargingScheduleSection,
		Err:     ErrInvalidValue,
	})
}

func TestNewChargingSchedule_LaterPeriodsAnyOrder(t *testing.T) {
	t.Parallel()

	// The spec states no order for the periods after the first.
	_, err := NewChargingSchedule(ChargingScheduleFields{
		Duration:         nil,
		StartSchedule:    nil,
		ChargingRateUnit: ChargingRateUnitTypeA,
		ChargingSchedulePeriod: []ChargingSchedulePeriod{
			mustPeriod(t, sampleZero, testLimitAmps),
			mustPeriod(t, sampleTenMinutes, "8"),
			mustPeriod(t, sampleFiveMinutes, "8"),
		},
		MinChargingRate: nil,
	})
	if err != nil {
		t.Errorf("NewChargingSchedule() error = %v, want nil", err)
	}
}

func TestNewChargingSchedule_NoPeriods(t *testing.T) {
	t.Parallel()

	_, err := NewChargingSchedule(ChargingScheduleFields{
		Duration:               nil,
		StartSchedule:          nil,
		ChargingRateUnit:       ChargingRateUnitTypeA,
		ChargingSchedulePeriod: nil,
		MinChargingRate:        nil,
	})

	requireValidationError(t, err, ValidationError{
		Field: fieldChargingSchedulePeriod,
		Type:  "ChargingSchedulePeriod",
		Value: "",
		Rule: "Required. List of ChargingSchedulePeriod elements defining " +
			"maximum power or current usage over time. [cardinality 1..*]",
		Section: chargingScheduleSection,
		Err:     ErrEmptyValue,
	})
}

func TestChargingSchedule_ChargingSchedulePeriodReturnsCopy(t *testing.T) {
	t.Parallel()

	schedule := mustSchedule(t)
	want := schedule.ChargingSchedulePeriod()[firstIndex].Limit().String()

	periods := schedule.ChargingSchedulePeriod()
	periods[firstIndex] = ChargingSchedulePeriod{}

	got := schedule.ChargingSchedulePeriod()[firstIndex].Limit().String()
	if got != want {
		t.Errorf(
			ErrorMethodMismatch,
			"ChargingSchedulePeriod()[0].Limit() after a change to a copy",
			got,
			want,
		)
	}
}

// TestNewChargingSchedule_NoSizeLimit checks that NewChargingSchedule adds
// no maximum number of periods, because section 7.13 states none.
func TestNewChargingSchedule_NoSizeLimit(t *testing.T) {
	t.Parallel()

	const periodCount = 10000

	periods := make([]ChargingSchedulePeriod, periodCount)
	for i := range periodCount {
		periods[i] = mustPeriod(t, i, testLimitAmps)
	}

	schedule, err := NewChargingSchedule(ChargingScheduleFields{
		Duration:               nil,
		StartSchedule:          nil,
		ChargingRateUnit:       ChargingRateUnitTypeW,
		ChargingSchedulePeriod: periods,
		MinChargingRate:        nil,
	})
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if got := len(schedule.ChargingSchedulePeriod()); got != periodCount {
		t.Errorf(
			ErrorMethodMismatch,
			"len(ChargingSchedulePeriod())",
			got,
			periodCount,
		)
	}
}
