package ocpp16types

import "testing"

func TestNewChargingSchedulePeriod_Valid(t *testing.T) {
	t.Parallel()

	phases := mustInteger(t, 3)
	fields := ChargingSchedulePeriodFields{
		StartPeriod:  mustInteger(t, 60),
		Limit:        mustDecimal(t, "-8.1"),
		NumberPhases: &phases,
	}

	period, err := NewChargingSchedulePeriod(fields)
	if err != nil {
		t.Fatalf("NewChargingSchedulePeriod() error = %v", err)
	}

	*fields.NumberPhases = mustInteger(t, 1)

	wantString(t, "StartPeriod()", period.StartPeriod().String(), "60")
	wantString(t, "Limit()", period.Limit().String(), "-8.1")
	wantString(t, "NumberPhases()", period.NumberPhases().String(), "3")
	wantString(
		t,
		"String()",
		period.String(),
		"ChargingSchedulePeriod{StartPeriod: 60, Limit: -8.1, NumberPhases: 3}",
	)
}

func TestNewChargingSchedulePeriod_NoNumberPhases(t *testing.T) {
	t.Parallel()

	period := mustPeriod(t, 0, "16")

	if period.NumberPhases() != nil {
		t.Errorf("NumberPhases() = %v, want nil", period.NumberPhases())
	}

	wantString(
		t,
		"String()",
		period.String(),
		"ChargingSchedulePeriod{StartPeriod: 0, Limit: 16}",
	)
}

func TestNewChargingSchedulePeriod_AnyNumberPhases(t *testing.T) {
	t.Parallel()

	// Section 7.14 gives numberPhases no range.
	for _, value := range []int{-1, 0, 4, 2147483647} {
		phases := mustInteger(t, value)

		_, err := NewChargingSchedulePeriod(ChargingSchedulePeriodFields{
			StartPeriod:  mustInteger(t, 0),
			Limit:        mustDecimal(t, "1"),
			NumberPhases: &phases,
		})
		if err != nil {
			t.Errorf("numberPhases %d: error = %v, want nil", value, err)
		}
	}
}

func TestNewChargingSchedulePeriod_OneFractionDigit(t *testing.T) {
	t.Parallel()

	// "8.10" is the number 8.1, which has one fraction digit.
	for _, text := range []string{"8", "8.1", "8.10", "-0.5", "0"} {
		_, err := NewChargingSchedulePeriod(ChargingSchedulePeriodFields{
			StartPeriod: mustInteger(t, 0),
			Limit:       mustDecimal(t, text),
		})
		if err != nil {
			t.Errorf("limit %q: error = %v, want nil", text, err)
		}
	}
}

// TestNewChargingSchedulePeriod_TextKeepsDigits checks that the one-digit
// rule of section 7.14 sees every digit of the wire text when the Decimal
// comes from NewDecimal, and that a float64 loses those digits.
func TestNewChargingSchedulePeriod_TextKeepsDigits(t *testing.T) {
	t.Parallel()

	const text = "8.10000000000000001"

	_, err := NewChargingSchedulePeriod(ChargingSchedulePeriodFields{
		StartPeriod: mustInteger(t, 0),
		Limit:       mustDecimal(t, text),
	})

	requireValidationError(t, err, ValidationError{
		Field:   "limit",
		Type:    decimalType,
		Value:   text,
		Rule:    "Accepts at most one digit fraction (e.g. 8.1)",
		Section: "7.14",
		Err:     ErrInvalidValue,
	})

	rounded, err := NewDecimalFromFloat64(8.10000000000000001)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if rounded.String() != "8.1" {
		t.Fatalf("NewDecimalFromFloat64 = %s, want 8.1", rounded)
	}

	_, err = NewChargingSchedulePeriod(ChargingSchedulePeriodFields{
		StartPeriod: mustInteger(t, 0),
		Limit:       rounded,
	})
	if err != nil {
		t.Errorf("rounded limit: error = %v, want nil", err)
	}
}

func TestNewChargingSchedulePeriod_TwoFractionDigits(t *testing.T) {
	t.Parallel()

	_, err := NewChargingSchedulePeriod(ChargingSchedulePeriodFields{
		StartPeriod: mustInteger(t, 0),
		Limit:       mustDecimal(t, "8.15"),
	})

	requireValidationError(t, err, ValidationError{
		Field:   "limit",
		Type:    decimalType,
		Value:   "8.15",
		Rule:    "Accepts at most one digit fraction (e.g. 8.1)",
		Section: "7.14",
		Err:     ErrInvalidValue,
	})
}
