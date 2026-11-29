package ocpp16types

import "testing"

const (
	// errUnexpectedFmt formats an unexpected error in a test failure.
	errUnexpectedFmt = "unexpected error: %v"
	// testNotADate is text that is not a dateTime.
	testNotADate = "not-a-date"
)

// Helpers that build validated values for the class tests. Each one fails
// the test if its constructor reports an error.

func mustInteger(t *testing.T, value int) Integer {
	t.Helper()

	integer, err := NewInteger(value)
	if err != nil {
		t.Fatalf("NewInteger(%d) error = %v", value, err)
	}

	return integer
}

func mustDecimal(t *testing.T, text string) Decimal {
	t.Helper()

	decimal, err := NewDecimal(text)
	if err != nil {
		t.Fatalf("NewDecimal(%q) error = %v", text, err)
	}

	return decimal
}

func mustDateTime(t *testing.T, text string) DateTime {
	t.Helper()

	dateTime, err := NewDateTime(text)
	if err != nil {
		t.Fatalf("NewDateTime(%q) error = %v", text, err)
	}

	return dateTime
}

func mustIdToken(t *testing.T, text string) IdToken {
	t.Helper()

	ciString, err := NewCiString20Type(text)
	if err != nil {
		t.Fatalf("NewCiString20Type(%q) error = %v", text, err)
	}

	return NewIdToken(ciString)
}

func mustSampledValue(t *testing.T, value string) SampledValue {
	t.Helper()

	sampledValue, err := NewSampledValue(SampledValueFields{Value: value})
	if err != nil {
		t.Fatalf("NewSampledValue(%q) error = %v", value, err)
	}

	return sampledValue
}

func mustPeriod(t *testing.T, start int, limit string) ChargingSchedulePeriod {
	t.Helper()

	period, err := NewChargingSchedulePeriod(ChargingSchedulePeriodFields{
		StartPeriod: mustInteger(t, start),
		Limit:       mustDecimal(t, limit),
	})
	if err != nil {
		t.Fatalf("NewChargingSchedulePeriod() error = %v", err)
	}

	return period
}

func mustSchedule(t *testing.T) ChargingSchedule {
	t.Helper()

	schedule, err := NewChargingSchedule(ChargingScheduleFields{
		ChargingRateUnit: ChargingRateUnitTypeA,
		ChargingSchedulePeriod: []ChargingSchedulePeriod{
			mustPeriod(t, 0, "16"),
			mustPeriod(t, 3600, "8.1"),
		},
	})
	if err != nil {
		t.Fatalf("NewChargingSchedule() error = %v", err)
	}

	return schedule
}

func mustIdTagInfo(t *testing.T, status AuthorizationStatus) IdTagInfo {
	t.Helper()

	info, err := NewIdTagInfo(IdTagInfoFields{Status: status})
	if err != nil {
		t.Fatalf("NewIdTagInfo() error = %v", err)
	}

	return info
}

// wantString fails the test if got is not want.
func wantString(t *testing.T, name, got, want string) {
	t.Helper()

	if got != want {
		t.Errorf(ErrorMethodMismatch, name, got, want)
	}
}
