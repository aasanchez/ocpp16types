package ocpp16types

import (
	"errors"
	"math"
	"strings"
	"testing"
)

const (
	testInvalidDuration = math.MaxInt32 + 1
	testNegativeDur     = -1
	testRateUnitW       = "W"
	testLimitDefault    = 32.0
	testLimitSecondary  = 16.0
	testDurationSeconds = 3600
	testMinChargingRate = 6.0
	testNegativeRate    = -1.0
	testStartPeriodSec  = 900
	testExpectedPeriods = 2
	testDaySeconds      = 86400
	testLateStartPeriod = 72000
)

func TestNewChargingSchedule_Valid(t *testing.T) {
	t.Parallel()

	input := ChargingScheduleInput{
		Duration:         nil,
		ChargingRateUnit: testRateUnitW,
		ChargingSchedulePeriod: []ChargingSchedulePeriodInput{
			{
				StartPeriod:  testStartPeriodZero,
				Limit:        testLimitDefault,
				NumberPhases: nil,
			},
		},
		MinChargingRate: nil,
		StartSchedule:   nil,
	}

	_, err := NewChargingSchedule(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}
}

func TestNewChargingSchedule_InvalidRateUnit(t *testing.T) {
	t.Parallel()

	input := ChargingScheduleInput{
		Duration:         nil,
		ChargingRateUnit: "X",
		ChargingSchedulePeriod: []ChargingSchedulePeriodInput{
			{
				StartPeriod:  testStartPeriodZero,
				Limit:        testLimitDefault,
				NumberPhases: nil,
			},
		},
		MinChargingRate: nil,
		StartSchedule:   nil,
	}

	_, err := NewChargingSchedule(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "invalid ChargingRateUnit")
	}
}

func TestNewChargingSchedule_EmptyPeriods(t *testing.T) {
	t.Parallel()

	input := ChargingScheduleInput{
		Duration:               nil,
		ChargingRateUnit:       testRateUnitW,
		ChargingSchedulePeriod: []ChargingSchedulePeriodInput{},
		MinChargingRate:        nil,
		StartSchedule:          nil,
	}

	_, err := NewChargingSchedule(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "empty ChargingSchedulePeriod")
	}
}

func TestNewChargingSchedule_WithOptionals(t *testing.T) {
	t.Parallel()

	duration := testDurationSeconds
	minRate := testMinChargingRate
	startSchedule := testTimestamp

	input := ChargingScheduleInput{
		Duration:         &duration,
		ChargingRateUnit: testRateUnitW,
		ChargingSchedulePeriod: []ChargingSchedulePeriodInput{
			{
				StartPeriod:  testStartPeriodZero,
				Limit:        testLimitDefault,
				NumberPhases: nil,
			},
		},
		MinChargingRate: &minRate,
		StartSchedule:   &startSchedule,
	}

	schedule, err := NewChargingSchedule(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if schedule.Duration() == nil {
		t.Errorf(ErrorWantNonNil, "ChargingSchedule.Duration()")
	}

	if schedule.MinChargingRate() == nil {
		t.Errorf(ErrorWantNonNil, "ChargingSchedule.MinChargingRate()")
	} else if got := schedule.MinChargingRate().String(); got != "6" {
		t.Errorf(ErrorMethodMismatch, "ChargingSchedule.MinChargingRate()", got, "6")
	}

	if schedule.StartSchedule() == nil {
		t.Errorf(ErrorWantNonNil, "ChargingSchedule.StartSchedule()")
	}
}

func TestNewChargingSchedule_NilOptionals(t *testing.T) {
	t.Parallel()

	input := ChargingScheduleInput{
		Duration:         nil,
		ChargingRateUnit: testRateUnitW,
		ChargingSchedulePeriod: []ChargingSchedulePeriodInput{
			{
				StartPeriod:  testStartPeriodZero,
				Limit:        testLimitDefault,
				NumberPhases: nil,
			},
		},
		MinChargingRate: nil,
		StartSchedule:   nil,
	}

	schedule, err := NewChargingSchedule(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if schedule.Duration() != nil {
		t.Errorf("ChargingSchedule.Duration() = %v, want nil",
			schedule.Duration())
	}

	if schedule.MinChargingRate() != nil {
		t.Errorf("ChargingSchedule.MinChargingRate() = %v, want nil",
			schedule.MinChargingRate())
	}

	if schedule.StartSchedule() != nil {
		t.Errorf("ChargingSchedule.StartSchedule() = %v, want nil",
			schedule.StartSchedule())
	}
}

func TestNewChargingSchedule_MultipleErrors(t *testing.T) {
	t.Parallel()

	input := ChargingScheduleInput{
		Duration:               nil,
		ChargingRateUnit:       "X",
		ChargingSchedulePeriod: []ChargingSchedulePeriodInput{},
		MinChargingRate:        nil,
		StartSchedule:          nil,
	}

	_, err := NewChargingSchedule(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "multiple validation errors")
	}
}

func TestNewChargingSchedule_InvalidDuration(t *testing.T) {
	t.Parallel()

	duration := testInvalidDuration
	input := ChargingScheduleInput{
		Duration:         &duration,
		ChargingRateUnit: testRateUnitW,
		ChargingSchedulePeriod: []ChargingSchedulePeriodInput{
			{
				StartPeriod:  testStartPeriodZero,
				Limit:        testLimitDefault,
				NumberPhases: nil,
			},
		},
		MinChargingRate: nil,
		StartSchedule:   nil,
	}

	_, err := NewChargingSchedule(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "invalid Duration")
	}
}

func TestNewChargingSchedule_InvalidStartSchedule(
	t *testing.T,
) {
	t.Parallel()

	badSchedule := testNotADate
	input := ChargingScheduleInput{
		Duration:         nil,
		ChargingRateUnit: testRateUnitW,
		ChargingSchedulePeriod: []ChargingSchedulePeriodInput{
			{
				StartPeriod:  testStartPeriodZero,
				Limit:        testLimitDefault,
				NumberPhases: nil,
			},
		},
		MinChargingRate: nil,
		StartSchedule:   &badSchedule,
	}

	_, err := NewChargingSchedule(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "invalid StartSchedule")
	}
}

// TestNewChargingSchedule_NegativeMinChargingRate checks that a negative
// minChargingRate is accepted. OCPP 1.6 section 7.13 states no minimum value
// for minChargingRate.
func TestNewChargingSchedule_NegativeMinChargingRate(
	t *testing.T,
) {
	t.Parallel()

	negativeRate := testNegativeRate
	input := ChargingScheduleInput{
		Duration:         nil,
		ChargingRateUnit: testRateUnitW,
		ChargingSchedulePeriod: []ChargingSchedulePeriodInput{
			{
				StartPeriod:  testStartPeriodZero,
				Limit:        testLimitDefault,
				NumberPhases: nil,
			},
		},
		MinChargingRate: &negativeRate,
		StartSchedule:   nil,
	}

	schedule, err := NewChargingSchedule(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	got := schedule.MinChargingRate()
	if got == nil || float64Of(t, *got) != testNegativeRate {
		t.Errorf(
			"ChargingSchedule.MinChargingRate() = %v, want %v",
			got,
			testNegativeRate,
		)
	}
}

func TestChargingSchedule_NilPeriods(t *testing.T) {
	t.Parallel()

	schedule := ChargingSchedule{
		duration:               nil,
		startSchedule:          nil,
		chargingRateUnit:       "",
		chargingSchedulePeriod: nil,
		minChargingRate:        nil,
	}
	if schedule.ChargingSchedulePeriod() != nil {
		t.Error(
			"ChargingSchedulePeriod() should be nil",
		)
	}
}

func TestChargingSchedule_String_Minimal(t *testing.T) {
	t.Parallel()

	input := ChargingScheduleInput{
		Duration:         nil,
		ChargingRateUnit: testRateUnitW,
		ChargingSchedulePeriod: []ChargingSchedulePeriodInput{
			{
				StartPeriod:  testStartPeriodZero,
				Limit:        testLimitDefault,
				NumberPhases: nil,
			},
		},
		MinChargingRate: nil,
		StartSchedule:   nil,
	}

	schedule, err := NewChargingSchedule(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	expected := "ChargingSchedule{RateUnit: W, Periods: [1 items]}"
	if schedule.String() != expected {
		t.Errorf(
			ErrorMethodMismatch,
			"ChargingSchedule.String()",
			schedule.String(),
			expected,
		)
	}
}

func TestChargingSchedule_String_AllOptionals(t *testing.T) {
	t.Parallel()

	duration := testDurationSeconds
	minRate := testMinChargingRate
	startSchedule := testTimestamp

	input := ChargingScheduleInput{
		Duration:         &duration,
		ChargingRateUnit: testRateUnitW,
		ChargingSchedulePeriod: []ChargingSchedulePeriodInput{
			{
				StartPeriod:  testStartPeriodZero,
				Limit:        testLimitDefault,
				NumberPhases: nil,
			},
		},
		MinChargingRate: &minRate,
		StartSchedule:   &startSchedule,
	}

	schedule, err := NewChargingSchedule(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	expected := "ChargingSchedule{RateUnit: W, Periods: [1 items], Duration: 3600, StartSchedule: 2024-01-15T10:30:00Z, MinChargingRate: 6}"
	if schedule.String() != expected {
		t.Errorf(
			ErrorMethodMismatch,
			"ChargingSchedule.String()",
			schedule.String(),
			expected,
		)
	}
}

func TestChargingSchedule_Getters(t *testing.T) {
	t.Parallel()

	input := ChargingScheduleInput{
		Duration:         nil,
		ChargingRateUnit: testRateUnitW,
		ChargingSchedulePeriod: []ChargingSchedulePeriodInput{
			{
				StartPeriod:  testStartPeriodZero,
				Limit:        testLimitDefault,
				NumberPhases: nil,
			},
			{
				StartPeriod:  testStartPeriodSec,
				Limit:        testLimitSecondary,
				NumberPhases: nil,
			},
		},
		MinChargingRate: nil,
		StartSchedule:   nil,
	}

	schedule, err := NewChargingSchedule(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if schedule.ChargingRateUnit() != ChargingRateUnitType(testRateUnitW) {
		t.Errorf(
			ErrorMethodMismatch,
			"ChargingSchedule.ChargingRateUnit()",
			schedule.ChargingRateUnit(),
			ChargingRateUnitType(testRateUnitW),
		)
	}

	periods := schedule.ChargingSchedulePeriod()
	if len(periods) != testExpectedPeriods {
		t.Errorf(
			ErrorMethodMismatch,
			"len(ChargingSchedule.ChargingSchedulePeriod())",
			len(periods),
			testExpectedPeriods,
		)
	}
}

func TestNewChargingSchedule_FullDay(t *testing.T) {
	t.Parallel()

	duration := testDaySeconds

	input := ChargingScheduleInput{
		Duration:         &duration,
		ChargingRateUnit: testRateUnitW,
		ChargingSchedulePeriod: []ChargingSchedulePeriodInput{
			{
				StartPeriod:  testStartPeriodZero,
				Limit:        testLimitDefault,
				NumberPhases: nil,
			},
			{
				StartPeriod:  testLateStartPeriod,
				Limit:        testLimitSecondary,
				NumberPhases: nil,
			},
		},
		MinChargingRate: nil,
		StartSchedule:   nil,
	}

	schedule, err := NewChargingSchedule(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if schedule.Duration() == nil {
		t.Fatalf(ErrorWantNonNil, "ChargingSchedule.Duration()")
	}

	if got := schedule.Duration().Value(); got != testDaySeconds {
		t.Errorf("Duration() = %d, want %d", got, testDaySeconds)
	}

	periods := schedule.ChargingSchedulePeriod()
	if len(periods) != testExpectedPeriods {
		t.Fatalf("len(periods) = %d, want %d", len(periods), testExpectedPeriods)
	}

	if got := periods[1].StartPeriod().Value(); got != testLateStartPeriod {
		t.Errorf("StartPeriod() = %d, want %d", got, testLateStartPeriod)
	}
}

func TestNewChargingSchedule_NonFiniteMinChargingRate(t *testing.T) {
	t.Parallel()

	tests := map[string]float64{
		"NaN":  math.NaN(),
		"+Inf": math.Inf(1),
		"-Inf": math.Inf(-1),
	}

	for name, rate := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := NewChargingSchedule(ChargingScheduleInput{
				Duration:         nil,
				ChargingRateUnit: testRateUnitW,
				ChargingSchedulePeriod: []ChargingSchedulePeriodInput{
					{StartPeriod: 0, Limit: testLimitDefault, NumberPhases: nil},
				},
				MinChargingRate: &rate,
				StartSchedule:   nil,
			})
			if !errors.Is(err, ErrInvalidValue) {
				t.Errorf("NewChargingSchedule(MinChargingRate=%s) error = %v, want ErrInvalidValue", name, err)
			}
		})
	}
}

func TestNewChargingSchedule_FirstStartPeriodNotZero(t *testing.T) {
	t.Parallel()

	input := ChargingScheduleInput{
		Duration:         nil,
		ChargingRateUnit: testRateUnitW,
		ChargingSchedulePeriod: []ChargingSchedulePeriodInput{
			{
				StartPeriod:  testStartPeriodSec,
				Limit:        testLimitDefault,
				NumberPhases: nil,
			},
		},
		MinChargingRate: nil,
		StartSchedule:   nil,
	}

	schedule, err := NewChargingSchedule(input)
	if !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("error = %v, want ErrInvalidValue", err)
	}

	requireValidationError(t, err, ValidationError{
		Field:   "chargingSchedulePeriod[0].startPeriod",
		Type:    "integer",
		Value:   "900",
		Rule:    firstStartPeriodRule,
		Section: "7.13",
		Err:     ErrInvalidValue,
	})

	if schedule.ChargingSchedulePeriod() != nil {
		t.Errorf("ChargingSchedulePeriod() = %v, want nil", schedule.ChargingSchedulePeriod())
	}
}

// TestNewChargingSchedule_FirstStartPeriodNegative checks that a negative
// first startPeriod fails the first-period rule. Integer accepts the value,
// so the error comes from the SHALL rule in 7.13.
func TestNewChargingSchedule_FirstStartPeriodNegative(t *testing.T) {
	t.Parallel()

	input := ChargingScheduleInput{
		Duration:         nil,
		ChargingRateUnit: testRateUnitW,
		ChargingSchedulePeriod: []ChargingSchedulePeriodInput{
			{
				StartPeriod:  testNegativeDur,
				Limit:        testLimitDefault,
				NumberPhases: nil,
			},
		},
		MinChargingRate: nil,
		StartSchedule:   nil,
	}

	_, err := NewChargingSchedule(input)
	if !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("error = %v, want ErrInvalidValue", err)
	}

	requireValidationError(t, err, ValidationError{
		Field:   "chargingSchedulePeriod[0].startPeriod",
		Type:    "integer",
		Value:   "-1",
		Rule:    firstStartPeriodRule,
		Section: "7.13",
		Err:     ErrInvalidValue,
	})
}

// TestNewChargingSchedule_FirstStartPeriodOutOfRange checks that a first
// startPeriod outside the Integer range is reported once, as an Integer
// error, and not also as a first-period error.
func TestNewChargingSchedule_FirstStartPeriodOutOfRange(t *testing.T) {
	t.Parallel()

	input := ChargingScheduleInput{
		Duration:         nil,
		ChargingRateUnit: testRateUnitW,
		ChargingSchedulePeriod: []ChargingSchedulePeriodInput{
			{
				StartPeriod:  testInvalidDuration,
				Limit:        testLimitDefault,
				NumberPhases: nil,
			},
		},
		MinChargingRate: nil,
		StartSchedule:   nil,
	}

	_, err := NewChargingSchedule(input)
	if !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("error = %v, want ErrInvalidValue", err)
	}

	if strings.Contains(err.Error(), firstStartPeriodRule) {
		t.Errorf("error %q reports the first-period rule twice", err)
	}
}

// TestNewChargingSchedule_LaterPeriodsUnordered checks that only the first
// startPeriod is fixed. OCPP 1.6 section 7.13 states no order for later
// periods.
func TestNewChargingSchedule_LaterPeriodsUnordered(t *testing.T) {
	t.Parallel()

	input := ChargingScheduleInput{
		Duration:         nil,
		ChargingRateUnit: testRateUnitW,
		ChargingSchedulePeriod: []ChargingSchedulePeriodInput{
			{
				StartPeriod:  testStartPeriodZero,
				Limit:        testLimitDefault,
				NumberPhases: nil,
			},
			{
				StartPeriod:  testLateStartPeriod,
				Limit:        testLimitSecondary,
				NumberPhases: nil,
			},
			{
				StartPeriod:  testStartPeriodSec,
				Limit:        testLimitDefault,
				NumberPhases: nil,
			},
		},
		MinChargingRate: nil,
		StartSchedule:   nil,
	}

	schedule, err := NewChargingSchedule(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := len(schedule.ChargingSchedulePeriod()); got != len(input.ChargingSchedulePeriod) {
		t.Errorf("len(ChargingSchedulePeriod()) = %d, want %d", got, len(input.ChargingSchedulePeriod))
	}
}

func TestNewChargingSchedule_MinChargingRateFractionDigits(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		rate    float64
		wantErr bool
	}{
		"one fraction digit":  {rate: 8.1, wantErr: false},
		"two fraction digits": {rate: 8.15, wantErr: true},
		"float noise":         {rate: 0.30000000000000004, wantErr: true},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			rate := test.rate

			schedule, err := NewChargingSchedule(ChargingScheduleInput{
				Duration:         nil,
				ChargingRateUnit: testRateUnitW,
				ChargingSchedulePeriod: []ChargingSchedulePeriodInput{
					{StartPeriod: 0, Limit: testLimitDefault, NumberPhases: nil},
				},
				MinChargingRate: &rate,
				StartSchedule:   nil,
			})

			if test.wantErr {
				if !errors.Is(err, ErrInvalidValue) {
					t.Errorf("NewChargingSchedule(MinChargingRate=%v) error = %v, want ErrInvalidValue", rate, err)
				}

				return
			}

			if err != nil {
				t.Fatalf(errUnexpectedFmt, err)
			}

			if got := schedule.MinChargingRate().String(); got != "8.1" {
				t.Errorf(ErrorMethodMismatch, "ChargingSchedule.MinChargingRate()", got, "8.1")
			}
		})
	}
}

func TestChargingSchedule_MinChargingRateReturnsCopy(t *testing.T) {
	t.Parallel()

	rate := testMinChargingRate

	schedule, err := NewChargingSchedule(ChargingScheduleInput{
		Duration:         nil,
		ChargingRateUnit: testRateUnitW,
		ChargingSchedulePeriod: []ChargingSchedulePeriodInput{
			{StartPeriod: 0, Limit: testLimitDefault, NumberPhases: nil},
		},
		MinChargingRate: &rate,
		StartSchedule:   nil,
	})
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	*schedule.MinChargingRate() = Decimal{value: "99"}

	if got := schedule.MinChargingRate().String(); got != "6" {
		t.Errorf(ErrorMethodMismatch, "ChargingSchedule.MinChargingRate()", got, "6")
	}
}

// TestNewChargingSchedule_NegativeDuration checks that duration accepts a
// negative value. 7.13 types duration as integer and states no range for it.
func TestNewChargingSchedule_NegativeDuration(t *testing.T) {
	t.Parallel()

	duration := testNegativeDur
	input := ChargingScheduleInput{
		Duration:         &duration,
		ChargingRateUnit: testRateUnitW,
		ChargingSchedulePeriod: []ChargingSchedulePeriodInput{
			{
				StartPeriod:  testStartPeriodZero,
				Limit:        testLimitDefault,
				NumberPhases: nil,
			},
		},
		MinChargingRate: nil,
		StartSchedule:   nil,
	}

	schedule, err := NewChargingSchedule(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if got := schedule.Duration().Value(); got != testNegativeDur {
		t.Errorf(ErrorMethodMismatch, "Duration", got, testNegativeDur)
	}
}

func TestChargingSchedule_ChargingSchedulePeriodReturnsCopy(t *testing.T) {
	t.Parallel()

	schedule, err := NewChargingSchedule(ChargingScheduleInput{
		Duration:         nil,
		ChargingRateUnit: testRateUnitW,
		ChargingSchedulePeriod: []ChargingSchedulePeriodInput{
			{
				StartPeriod:  testStartPeriodZero,
				Limit:        testLimitDefault,
				NumberPhases: nil,
			},
		},
		MinChargingRate: nil,
		StartSchedule:   nil,
	})
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	want := schedule.ChargingSchedulePeriod()[0].Limit().String()

	periods := schedule.ChargingSchedulePeriod()
	periods[0] = ChargingSchedulePeriod{}

	got := schedule.ChargingSchedulePeriod()[0].Limit().String()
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
// no maximum number of periods (section 7.13 states none) and reports one
// error for each invalid period.
func TestNewChargingSchedule_NoSizeLimit(t *testing.T) {
	t.Parallel()

	const (
		periodCount  = 10000
		invalidLimit = 8.15
	)

	valid := make([]ChargingSchedulePeriodInput, periodCount)
	invalid := make([]ChargingSchedulePeriodInput, periodCount)

	for i := range periodCount {
		valid[i] = ChargingSchedulePeriodInput{
			StartPeriod:  i,
			Limit:        testLimitDefault,
			NumberPhases: nil,
		}
		invalid[i] = ChargingSchedulePeriodInput{
			StartPeriod:  i,
			Limit:        invalidLimit,
			NumberPhases: nil,
		}
	}

	schedule, err := NewChargingSchedule(ChargingScheduleInput{
		Duration:               nil,
		ChargingRateUnit:       testRateUnitW,
		ChargingSchedulePeriod: valid,
		MinChargingRate:        nil,
		StartSchedule:          nil,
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

	_, err = NewChargingSchedule(ChargingScheduleInput{
		Duration:               nil,
		ChargingRateUnit:       testRateUnitW,
		ChargingSchedulePeriod: invalid,
		MinChargingRate:        nil,
		StartSchedule:          nil,
	})

	if got := len(ValidationErrors(err)); got != periodCount {
		t.Errorf(ErrorMethodMismatch, "len(ValidationErrors(err))", got, periodCount)
	}
}
