package ocpp16types

import (
	"errors"
	"math"
	"testing"
)

const (
	testPhases             = 3
	testInvalidStartPeriod = math.MaxInt32 + 1
	testNegativeStart      = -1
	testPhasesZero         = 0
	testPhasesAboveThree   = 4
	testNegativePhases     = -1
	testPhasesOverflow     = math.MaxInt32 + 1
	testStartPeriod        = 60
	testStartPeriodZero    = 0
	testNegativeLimit      = "-1"
)

func TestNewChargingSchedulePeriod_Valid(t *testing.T) {
	t.Parallel()

	input := ChargingSchedulePeriodInput{
		StartPeriod:  testStartPeriodZero,
		Limit:        testLimitDefault,
		NumberPhases: nil,
	}

	_, err := NewChargingSchedulePeriod(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}
}

func TestNewChargingSchedulePeriod_WithPhases(t *testing.T) {
	t.Parallel()

	input := ChargingSchedulePeriodInput{
		StartPeriod:  testStartPeriodZero,
		Limit:        testLimitDefault,
		NumberPhases: new(testPhases),
	}

	csp, err := NewChargingSchedulePeriod(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if csp.NumberPhases() == nil {
		t.Errorf(ErrorWantNonNil, "ChargingSchedulePeriod.NumberPhases()")
	}
}

func TestNewChargingSchedulePeriod_InvalidStartPeriod(t *testing.T) {
	t.Parallel()

	input := ChargingSchedulePeriodInput{
		StartPeriod:  testInvalidStartPeriod,
		Limit:        testLimitDefault,
		NumberPhases: nil,
	}

	_, err := NewChargingSchedulePeriod(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "invalid StartPeriod")
	}
}

// OCPP 1.6 section 7.14 states no range for numberPhases, so values outside
// 1 to 3, including negative values, are accepted.
func TestNewChargingSchedulePeriod_PhasesOutsideOneToThree(t *testing.T) {
	t.Parallel()

	for _, phases := range []int{testPhasesZero, testPhasesAboveThree, testNegativePhases} {
		input := ChargingSchedulePeriodInput{
			StartPeriod:  testStartPeriodZero,
			Limit:        testLimitDefault,
			NumberPhases: new(phases),
		}

		csp, err := NewChargingSchedulePeriod(input)
		if err != nil {
			t.Fatalf(errUnexpectedFmt, err)
		}

		if csp.NumberPhases() == nil {
			t.Fatalf(ErrorWantNonNil, "ChargingSchedulePeriod.NumberPhases()")
		}

		if got := int(csp.NumberPhases().Value()); got != phases {
			t.Errorf("ChargingSchedulePeriod.NumberPhases() = %d, want %d", got, phases)
		}
	}
}

// numberPhases is an integer field, so NewInteger still rejects a value
// outside the signed 32-bit range.
func TestNewChargingSchedulePeriod_PhasesInvalidInteger(t *testing.T) {
	t.Parallel()

	input := ChargingSchedulePeriodInput{
		StartPeriod:  testStartPeriodZero,
		Limit:        testLimitDefault,
		NumberPhases: new(testPhasesOverflow),
	}

	csp, err := NewChargingSchedulePeriod(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "out-of-range NumberPhases")
	}

	if !errors.Is(err, ErrInvalidValue) {
		t.Errorf("error = %v, want ErrInvalidValue", err)
	}

	if csp != (ChargingSchedulePeriod{}) {
		t.Errorf("ChargingSchedulePeriod = %v, want zero value", csp)
	}
}

func TestNewChargingSchedulePeriod_NilPhases(t *testing.T) {
	t.Parallel()

	input := ChargingSchedulePeriodInput{
		StartPeriod:  testStartPeriodZero,
		Limit:        testLimitDefault,
		NumberPhases: nil,
	}

	csp, err := NewChargingSchedulePeriod(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if csp.NumberPhases() != nil {
		t.Errorf(
			"ChargingSchedulePeriod.NumberPhases() = %v, want nil",
			csp.NumberPhases(),
		)
	}
}

// TestNewChargingSchedulePeriod_NegativeLimit checks that a negative limit is
// accepted. OCPP 1.6 section 7.14 states no minimum value for limit.
func TestNewChargingSchedulePeriod_NegativeLimit(
	t *testing.T,
) {
	t.Parallel()

	input := ChargingSchedulePeriodInput{
		StartPeriod:  testStartPeriodZero,
		Limit:        testNegativeLimit,
		NumberPhases: nil,
	}

	csp, err := NewChargingSchedulePeriod(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if csp.Limit().String() != testNegativeLimit {
		t.Errorf(
			ErrorMethodMismatch,
			"ChargingSchedulePeriod.Limit()",
			csp.Limit(),
			testNegativeLimit,
		)
	}
}

func TestChargingSchedulePeriod_String(t *testing.T) {
	t.Parallel()

	input := ChargingSchedulePeriodInput{
		StartPeriod:  testStartPeriodZero,
		Limit:        testLimitDefault,
		NumberPhases: nil,
	}

	csp, err := NewChargingSchedulePeriod(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	expected := "ChargingSchedulePeriod{StartPeriod: 0, Limit: 32}"
	if csp.String() != expected {
		t.Errorf(
			ErrorMethodMismatch,
			"ChargingSchedulePeriod.String()",
			csp.String(),
			expected,
		)
	}
}

func TestChargingSchedulePeriod_String_WithPhases(
	t *testing.T,
) {
	t.Parallel()

	input := ChargingSchedulePeriodInput{
		StartPeriod:  testStartPeriodZero,
		Limit:        testLimitDefault,
		NumberPhases: new(testPhases),
	}

	csp, err := NewChargingSchedulePeriod(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	expected := "ChargingSchedulePeriod{StartPeriod: 0, Limit: 32, NumberPhases: 3}"
	if csp.String() != expected {
		t.Errorf(
			ErrorMethodMismatch,
			"ChargingSchedulePeriod.String()",
			csp.String(),
			expected,
		)
	}
}

func TestChargingSchedulePeriod_Getters(t *testing.T) {
	t.Parallel()

	input := ChargingSchedulePeriodInput{
		StartPeriod:  testStartPeriod,
		Limit:        testLimitSecondary,
		NumberPhases: nil,
	}

	csp, err := NewChargingSchedulePeriod(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if csp.StartPeriod().Value() != testStartPeriod {
		t.Errorf(
			ErrorMethodMismatch,
			"ChargingSchedulePeriod.StartPeriod().Value()",
			csp.StartPeriod().Value(),
			testStartPeriod,
		)
	}

	if csp.Limit().String() != testLimitSecondary {
		t.Errorf(
			ErrorMethodMismatch,
			"ChargingSchedulePeriod.Limit()",
			csp.Limit(),
			testLimitSecondary,
		)
	}
}

// TestNewChargingSchedulePeriod_LimitNotDecimal checks that text which is
// not decimal notation fails, with the field path and section 7.14.
func TestNewChargingSchedulePeriod_LimitNotDecimal(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"empty":    "",
		"NaN":      "NaN",
		"Inf":      "Inf",
		"exponent": "1e3",
		"space":    "8.1 ",
		"comma":    "8,1",
	}

	for name, limit := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := NewChargingSchedulePeriod(ChargingSchedulePeriodInput{
				StartPeriod:  testStartPeriodZero,
				Limit:        limit,
				NumberPhases: nil,
			})
			requireValidationError(t, err, ValidationError{
				Field:   "limit",
				Type:    "decimal",
				Value:   limit,
				Rule:    decimalNotationRule,
				Section: "7.14",
				Err:     ErrInvalidValue,
			})
		})
	}
}

func TestNewChargingSchedulePeriod_LimitFractionDigits(t *testing.T) {
	t.Parallel()

	accepted := map[string]struct {
		limit string
		want  string
	}{
		"no fraction":        {limit: "32", want: "32"},
		"one fraction digit": {limit: "8.1", want: "8.1"},
		"zero":               {limit: "0", want: "0"},
		"large in watts":     {limit: "22000.5", want: "22000.5"},
		"trailing zeros":     {limit: "8.10", want: "8.1"},
		"plus sign":          {limit: "+16.0", want: "16"},
	}

	for name, test := range accepted {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			csp, err := NewChargingSchedulePeriod(ChargingSchedulePeriodInput{
				StartPeriod:  testStartPeriodZero,
				Limit:        test.limit,
				NumberPhases: nil,
			})
			if err != nil {
				t.Fatalf(errUnexpectedFmt, err)
			}

			if got := csp.Limit().String(); got != test.want {
				t.Errorf(ErrorMethodMismatch, "ChargingSchedulePeriod.Limit()", got, test.want)
			}
		})
	}

	rejected := map[string]string{
		"two fraction digits":  "8.15",
		"many fraction digits": "0.30000000000000004",
		"small fraction":       "0.05",
		// As a float64 this text reads as 8.1. As text it keeps its
		// 17 fraction digits and fails.
		"hidden digit": "8.10000000000000001",
	}

	for name, limit := range rejected {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := NewChargingSchedulePeriod(ChargingSchedulePeriodInput{
				StartPeriod:  testStartPeriodZero,
				Limit:        limit,
				NumberPhases: nil,
			})
			if !errors.Is(err, ErrInvalidValue) {
				t.Errorf("NewChargingSchedulePeriod(Limit=%q) error = %v, want ErrInvalidValue", limit, err)
			}
		})
	}
}

func TestNewChargingSchedulePeriod_LimitTwoFractionDigitsMessage(t *testing.T) {
	t.Parallel()

	_, err := NewChargingSchedulePeriod(ChargingSchedulePeriodInput{
		StartPeriod:  testStartPeriodZero,
		Limit:        "8.15",
		NumberPhases: nil,
	})

	requireValidationError(t, err, ValidationError{
		Field:   "limit",
		Type:    "decimal",
		Value:   "8.15",
		Rule:    "Accepts at most one digit fraction (e.g. 8.1)",
		Section: "7.14",
		Err:     ErrInvalidValue,
	})

	want := `limit: invalid value (4 bytes): Accepts at most one digit ` +
		`fraction (e.g. 8.1) (decimal, OCPP 1.6 section 7.14)`
	if err.Error() != want {
		t.Errorf(ErrorMethodMismatch, "NewChargingSchedulePeriod error", err, want)
	}
}

// TestNewChargingSchedulePeriod_NegativeStartPeriod checks that a single
// period accepts a negative startPeriod. 7.14 types startPeriod as integer
// and states no range for it.
func TestNewChargingSchedulePeriod_NegativeStartPeriod(t *testing.T) {
	t.Parallel()

	input := ChargingSchedulePeriodInput{
		StartPeriod:  testNegativeStart,
		Limit:        testLimitDefault,
		NumberPhases: nil,
	}

	csp, err := NewChargingSchedulePeriod(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if got := csp.StartPeriod().Value(); got != testNegativeStart {
		t.Errorf(ErrorMethodMismatch, "StartPeriod", got, testNegativeStart)
	}
}
