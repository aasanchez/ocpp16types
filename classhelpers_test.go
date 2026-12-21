//go:build !functional && !integration

package ocpp16types

import "testing"

const (
	// errUnexpectedFmt formats an unexpected error in a test failure.
	errUnexpectedFmt = "unexpected error: %v"
	// testNotADate is text that is not a dateTime.
	testNotADate = "not-a-date"
	// firstIndex and secondIndex are the indexes of the first two elements
	// of a list.
	firstIndex  = 0
	secondIndex = 1
	// noItems, oneItem and twoItems are lengths of a list.
	noItems  = 0
	oneItem  = 1
	twoItems = 2
	// sampleZero, sampleOne and sampleTwo are integer values, such as a
	// startPeriod, a stackLevel or a chargingProfileId.
	sampleZero = 0
	sampleOne  = 1
	sampleTwo  = 2
	// sampleNegative is an integer below the minimum of 0 that section 7.8
	// sets for stackLevel.
	sampleNegative = -1
	// sampleTransactionId is the transactionId that the tests use.
	sampleTransactionId = 42
	// sampleMinute, sampleHour and sampleTwoHours are periods in seconds.
	sampleTenSeconds  = 10
	sampleMinute      = 60
	sampleFiveMinutes = 300
	sampleTenMinutes  = 600
	sampleHour        = 3600
	sampleTwoHours    = 7200
	// samplePhases is the numberPhases of a three-phase period.
	samplePhases = 3
	// testUnknownValue is not a value of any enumeration.
	testUnknownValue = "Bogus"
	// testLimitAmps is a period limit of 16 A.
	testLimitAmps = "16"
	// testIdTag is an idTag that the tests use.
	testIdTag = "RFID-1"
	// testTimestamp2025 is a dateTime that the class tests use.
	testTimestamp2025 = "2025-01-02T15:00:00Z"
	// testMeterReading is a sampled value that the tests use.
	testMeterReading = "1250"
	// The spec names of the fields that the tests check.
	fieldLimit                  = "limit"
	fieldStatus                 = "status"
	fieldSampledValue           = "sampledValue"
	fieldChargingRateUnit       = "chargingRateUnit"
	fieldChargingSchedulePeriod = "chargingSchedulePeriod"
	// The spec names of the types that the tests check.
	typeAuthorizationStatus = "AuthorizationStatus"
	typeSampledValue        = "SampledValue"
	// The sections of OCPP 1.6 that define the types the tests check.
	sectionAuthorizationStatus    = "7.2"
	sectionChargingSchedulePeriod = "7.14"
	sectionCiString20             = "7.15"
	sectionIdTagInfo              = "7.27"
	sectionMeterValue             = "7.33"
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

	sampledValue, err := NewSampledValue(SampledValueFields{
		Value:     value,
		Context:   nil,
		Format:    nil,
		Measurand: nil,
		Phase:     nil,
		Location:  nil,
		Unit:      nil,
	})
	if err != nil {
		t.Fatalf("NewSampledValue(%q) error = %v", value, err)
	}

	return sampledValue
}

func mustPeriod(t *testing.T, start int, limit string) ChargingSchedulePeriod {
	t.Helper()

	period, err := NewChargingSchedulePeriod(ChargingSchedulePeriodFields{
		StartPeriod:  mustInteger(t, start),
		Limit:        mustDecimal(t, limit),
		NumberPhases: nil,
	})
	if err != nil {
		t.Fatalf("NewChargingSchedulePeriod() error = %v", err)
	}

	return period
}

func mustSchedule(t *testing.T) ChargingSchedule {
	t.Helper()

	schedule, err := NewChargingSchedule(ChargingScheduleFields{
		Duration:         nil,
		StartSchedule:    nil,
		ChargingRateUnit: ChargingRateUnitTypeA,
		ChargingSchedulePeriod: []ChargingSchedulePeriod{
			mustPeriod(t, sampleZero, testLimitAmps),
			mustPeriod(t, sampleHour, "8.1"),
		},
		MinChargingRate: nil,
	})
	if err != nil {
		t.Fatalf("NewChargingSchedule() error = %v", err)
	}

	return schedule
}

func mustIdTagInfo(t *testing.T, status AuthorizationStatus) IdTagInfo {
	t.Helper()

	info, err := NewIdTagInfo(IdTagInfoFields{
		ExpiryDate:  nil,
		ParentIdTag: nil,
		Status:      status,
	})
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
