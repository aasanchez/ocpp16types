//go:build !functional && !integration

package ocpp16types_test

import (
	"fmt"
	"testing"

	st "github.com/evcorehq/ocpp16types"
)

// The class fuzzers build each field with its own constructor, as a
// transport library does, and then call the class constructor. On an error
// the constructor must return the zero value and only *ValidationError
// values that wrap ErrInvalidValue or ErrEmptyValue.

const (
	// seedMinute is a startPeriod of one minute, in seconds.
	seedMinute = 60
	// seedTenSeconds is a startPeriod of ten seconds.
	seedTenSeconds = 10
	// seedThreePhases is a numberPhases of a three-phase period.
	seedThreePhases = 3
	// seedNegativePhases is a numberPhases below 0.
	seedNegativePhases = -5
	// seedNoPeriods, seedOnePeriod and seedThreePeriods are counts of
	// periods or sampled values.
	seedNoPeriods    uint8 = 0
	seedOnePeriod    uint8 = 1
	seedThreePeriods uint8 = 3
	// maxLimitFraction is the number of fraction digits that limit accepts
	// (section 7.14: "Accepts at most one digit fraction").
	maxLimitFraction = 1
	// firstStartPeriod is the only valid startPeriod of the first period
	// (errata v4.0 item 4.17).
	firstStartPeriod = 0
	// minStackLevel is the lowest stackLevel (section 7.8: "integer >=0").
	minStackLevel = 0
	// seedBogus is a seed that is not a value of any enumeration.
	seedBogus = "Bogus"
)

func FuzzChargingSchedulePeriod(f *testing.F) {
	f.Add(seedZero, "8.1", seedThreePhases, true)
	f.Add(seedMinute, "8.15", seedZero, false)
	f.Add(seedMinusOne, "8.123", seedNegativePhases, true)

	f.Fuzz(func(
		t *testing.T,
		start int,
		limitText string,
		phases int,
		hasPhases bool,
	) {
		var numberPhases *st.Integer
		if hasPhases {
			numberPhases = new(buildInteger(t, phases, "numberPhases"))
		}

		checkChargingSchedulePeriod(t, start, limitText, numberPhases)
	})
}

// checkChargingSchedulePeriod checks that NewChargingSchedulePeriod accepts
// a limit exactly when it has at most one fraction digit.
func checkChargingSchedulePeriod(
	t *testing.T,
	start int,
	limitText string,
	numberPhases *st.Integer,
) {
	t.Helper()
	skipLarge(t, limitText)

	fields := st.ChargingSchedulePeriodFields{
		StartPeriod:  buildInteger(t, start, "startPeriod"),
		Limit:        buildDecimal(t, limitText, "limit"),
		NumberPhases: numberPhases,
	}

	period, err := st.NewChargingSchedulePeriod(fields)
	if err != nil {
		checkRejected(t, period, err, isExpectedError)

		if fields.Limit.FractionDigits() <= maxLimitFraction {
			t.Fatalf("limit %s has one fraction digit, error = %v",
				fields.Limit, err)
		}

		return
	}

	if fields.Limit.FractionDigits() > maxLimitFraction ||
		period.Limit() != fields.Limit {
		t.Fatalf("limit %s accepted as %s", fields.Limit, period.Limit())
	}
}

func FuzzChargingSchedule(f *testing.F) {
	f.Add("A", seedZero, seedOnePeriod, "6.1", true)
	f.Add("W", seedTenSeconds, seedThreePeriods, "0.25", false)
	f.Add("kW", seedZero, seedNoPeriods, "1", true)

	f.Fuzz(func(
		t *testing.T,
		unit string,
		firstStart int,
		count uint8,
		rateText string,
		hasRate bool,
	) {
		skipLarge(t, rateText)

		var rate *st.Decimal
		if hasRate {
			rate = new(buildDecimal(t, rateText, "minChargingRate"))
		}

		checkChargingSchedule(t, unit, firstStart, count, rate)
	})
}

// checkChargingSchedule checks that NewChargingSchedule accepts only a
// valid unit and a non-empty list of periods that starts at 0.
func checkChargingSchedule(
	t *testing.T,
	unit string,
	firstStart int,
	count uint8,
	rate *st.Decimal,
) {
	t.Helper()
	skipLarge(t, unit)

	startPeriod := buildInteger(t, firstStart, "startPeriod")
	fields := st.ChargingScheduleFields{
		Duration:               nil,
		StartSchedule:          nil,
		ChargingRateUnit:       st.ChargingRateUnitType(unit),
		ChargingSchedulePeriod: buildPeriods(t, startPeriod, count),
		MinChargingRate:        rate,
	}

	schedule, err := st.NewChargingSchedule(fields)
	if err != nil {
		checkRejectedClass(t, schedule, st.ChargingSchedule{}, err)

		return
	}

	if !schedule.ChargingRateUnit().IsValid() || count == seedNoPeriods ||
		firstStart != firstStartPeriod {
		t.Fatalf("invalid schedule accepted: %v", schedule)
	}
}

func FuzzChargingProfile(f *testing.F) {
	f.Add("TxProfile", "Absolute", "", false, seedZero, true)
	f.Add("TxDefaultProfile", "Recurring", "Daily", true, seedOne, false)
	f.Add(seedBogus, "Relative", "Weekly", true, seedMinusOne, true)

	f.Fuzz(func(
		t *testing.T,
		purpose, kind, recurrency string,
		hasRecurrency bool,
		stackLevel int,
		hasTransaction bool,
	) {
		skipLarge(t, purpose+kind+recurrency)

		fields := st.ChargingProfileFields{
			ChargingProfileId:      st.Integer{},
			TransactionId:          nil,
			StackLevel:             buildInteger(t, stackLevel, "stackLevel"),
			ChargingProfilePurpose: st.ChargingProfilePurposeType(purpose),
			ChargingProfileKind:    st.ChargingProfileKindType(kind),
			RecurrencyKind:         nil,
			ValidFrom:              nil,
			ValidTo:                nil,
			ChargingSchedule:       buildSchedule(t),
		}

		if hasRecurrency {
			fields.RecurrencyKind = new(st.RecurrencyKindType(recurrency))
		}

		if hasTransaction {
			fields.TransactionId = &st.Integer{}
		}

		checkChargingProfile(t, fields)
	})
}

// checkChargingProfile checks that NewChargingProfile accepts only the
// profiles that meet the rules of section 7.8.
func checkChargingProfile(t *testing.T, fields st.ChargingProfileFields) {
	t.Helper()

	profile, err := st.NewChargingProfile(fields)
	if err != nil {
		checkRejectedClass(t, profile, st.ChargingProfile{}, err)

		return
	}

	checkProfileAccepted(t, profile, fields.StackLevel.Value())
}

// checkProfileAccepted fails t when profile breaks a rule of section 7.8.
func checkProfileAccepted(
	t *testing.T,
	profile st.ChargingProfile,
	stackLevel int32,
) {
	t.Helper()

	purpose := profile.ChargingProfilePurpose()
	kind := profile.ChargingProfileKind()
	transactionOnTxProfile := profile.TransactionId() == nil ||
		purpose == st.ChargingProfilePurposeTypeTxProfile
	recurrencyOnRecurring := profile.RecurrencyKind() == nil ||
		kind == st.ChargingProfileKindTypeRecurring

	if stackLevel < minStackLevel || !purpose.IsValid() ||
		!kind.IsValid() || !transactionOnTxProfile ||
		!recurrencyOnRecurring {
		t.Fatalf("invalid profile accepted: %v", profile)
	}
}

func FuzzSampledValue(f *testing.F) {
	f.Add(
		"12.5",
		"Sample.Periodic",
		"Raw",
		"Energy.Active.Import.Register",
		"L1",
		"Outlet",
		"kWh",
	)
	f.Add("", "", "", "", "", "", "")
	f.Add(
		"21 \xc2\xb0C",
		seedBogus,
		seedBogus,
		seedBogus,
		"L4",
		seedBogus,
		seedBogus,
	)

	f.Fuzz(func(
		t *testing.T,
		value, context, format, measurand, phase, location, unit string,
	) {
		skipLarge(t, value+context+format+measurand+phase+location+unit)

		checkSampledValue(t, st.SampledValueFields{
			Value:     value,
			Context:   new(st.ReadingContext(context)),
			Format:    new(st.ValueFormat(format)),
			Measurand: new(st.Measurand(measurand)),
			Phase:     new(st.Phase(phase)),
			Location:  new(st.Location(location)),
			Unit:      new(st.UnitOfMeasure(unit)),
		})
	})
}

// checkSampledValue checks that NewSampledValue accepts only valid
// enumeration values and keeps the value.
func checkSampledValue(t *testing.T, fields st.SampledValueFields) {
	t.Helper()

	sampledValue, err := st.NewSampledValue(fields)
	if err != nil {
		checkRejected(t, sampledValue, err, isExpectedError)

		return
	}

	if sampledValue.Value() != fields.Value ||
		!sampledValue.Unit().IsValid() ||
		!sampledValue.Phase().IsValid() {
		t.Fatalf("invalid sampled value accepted: %v", sampledValue)
	}
}

func FuzzMeterValue(f *testing.F) {
	f.Add("2025-01-02T15:00:00Z", seedOnePeriod)
	f.Add("2025-01-02T15:00:00+01:00", seedNoPeriods)

	f.Fuzz(checkMeterValue)
}

// checkMeterValue checks that NewMeterValue accepts a list of count sampled
// values exactly when count is not 0.
func checkMeterValue(t *testing.T, timestampText string, count uint8) {
	skipLarge(t, timestampText)

	timestamp, err := st.NewDateTime(timestampText)
	if err != nil {
		t.Skip("timestamp is not a dateTime")
	}

	meterValue, err := st.NewMeterValue(st.MeterValueFields{
		Timestamp:    timestamp,
		SampledValue: make([]st.SampledValue, int(count)),
	})
	if err != nil {
		if !isExpectedError(err) || count != seedNoPeriods {
			t.Fatalf("count %d: error = %v", count, err)
		}

		return
	}

	if len(meterValue.SampledValue()) != int(count) {
		t.Fatalf("SampledValue() has %d items, want %d",
			len(meterValue.SampledValue()), count)
	}
}

func FuzzAuthorizationData(f *testing.F) {
	f.Add("RFID-1", "Accepted", true)
	f.Add("", "", true)
	f.Add("RFID-2", seedBogus, false)

	f.Fuzz(func(t *testing.T, idTag, status string, hasInfo bool) {
		skipLarge(t, idTag+status)

		ciString, err := st.NewCiString20Type(idTag)
		if err != nil {
			t.Skip("idTag is not a CiString20Type")
		}

		fields := st.AuthorizationDataFields{
			IdTag:     st.NewIdToken(ciString),
			IdTagInfo: nil,
		}

		if hasInfo {
			fields.IdTagInfo = buildIdTagInfo(t, status)
		}

		checkAuthorizationData(t, fields)
	})
}

// checkAuthorizationData checks that NewAuthorizationData keeps the idTag
// and the idTagInfo it is given.
func checkAuthorizationData(
	t *testing.T,
	fields st.AuthorizationDataFields,
) {
	t.Helper()

	data, err := st.NewAuthorizationData(fields)
	if err != nil {
		t.Fatalf("NewAuthorizationData() error = %v", err)
	}

	if data.IdTag() != fields.IdTag ||
		(data.IdTagInfo() != nil) != (fields.IdTagInfo != nil) {
		t.Fatalf("NewAuthorizationData() = %v", data)
	}
}

func FuzzKeyValue(f *testing.F) {
	f.Add("MeterInterval", true, "300", true)
	f.Add("", false, "", false)

	f.Fuzz(func(
		t *testing.T,
		keyText string,
		readonly bool,
		valueText string,
		hasValue bool,
	) {
		skipLarge(t, keyText+valueText)

		key, err := st.NewCiString50Type(keyText)
		if err != nil {
			t.Skip("key is not a CiString50Type")
		}

		fields := st.KeyValueFields{Key: key, Readonly: readonly, Value: nil}

		if hasValue {
			fields.Value = buildCiString500(t, valueText)
		}

		checkKeyValue(t, fields)
	})
}

// checkKeyValue checks that NewKeyValue keeps the key, readonly and value
// it is given.
func checkKeyValue(t *testing.T, fields st.KeyValueFields) {
	t.Helper()

	keyValue := st.NewKeyValue(fields)

	if keyValue.Key() != fields.Key ||
		keyValue.Readonly() != fields.Readonly ||
		(keyValue.Value() != nil) != (fields.Value != nil) {
		t.Fatalf("NewKeyValue() = %v", keyValue)
	}
}

// buildInteger returns value as an Integer, and skips the input when value
// is not an Integer. field names the field in the skip message.
func buildInteger(t *testing.T, value int, field string) st.Integer {
	t.Helper()

	integer, err := st.NewInteger(value)
	if err != nil {
		t.Skip(field + " is not an Integer")
	}

	return integer
}

// buildDecimal returns text as a Decimal, and skips the input when text is
// not a decimal. field names the field in the skip message.
func buildDecimal(t *testing.T, text, field string) st.Decimal {
	t.Helper()

	decimal, err := st.NewDecimal(text)
	if err != nil {
		t.Skip(field + " is not a decimal")
	}

	return decimal
}

// buildCiString500 returns text as a CiString500Type, and skips the input
// when text is not one.
func buildCiString500(t *testing.T, text string) *st.CiString500Type {
	t.Helper()

	value, err := st.NewCiString500Type(text)
	if err != nil {
		t.Skip("value is not a CiString500Type")
	}

	return &value
}

// buildPeriods returns count periods that each start at startPeriod.
func buildPeriods(
	t *testing.T,
	startPeriod st.Integer,
	count uint8,
) []st.ChargingSchedulePeriod {
	t.Helper()

	periods := make([]st.ChargingSchedulePeriod, int(count))

	for index := range periods {
		period, err := st.NewChargingSchedulePeriod(
			st.ChargingSchedulePeriodFields{
				StartPeriod:  startPeriod,
				Limit:        st.Decimal{},
				NumberPhases: nil,
			},
		)
		if err != nil {
			t.Fatalf("NewChargingSchedulePeriod() error = %v", err)
		}

		periods[index] = period
	}

	return periods
}

// buildSchedule returns a valid ChargingSchedule with one period.
func buildSchedule(t *testing.T) st.ChargingSchedule {
	t.Helper()

	period, err := st.NewChargingSchedulePeriod(
		st.ChargingSchedulePeriodFields{
			StartPeriod:  st.Integer{},
			Limit:        st.Decimal{},
			NumberPhases: nil,
		},
	)
	if err != nil {
		t.Fatalf("NewChargingSchedulePeriod() error = %v", err)
	}

	schedule, err := st.NewChargingSchedule(st.ChargingScheduleFields{
		Duration:               nil,
		StartSchedule:          nil,
		ChargingRateUnit:       st.ChargingRateUnitTypeA,
		ChargingSchedulePeriod: []st.ChargingSchedulePeriod{period},
		MinChargingRate:        nil,
	})
	if err != nil {
		t.Fatalf("NewChargingSchedule() error = %v", err)
	}

	return schedule
}

// buildIdTagInfo returns an IdTagInfo with status, and skips the input when
// status is not an AuthorizationStatus.
func buildIdTagInfo(t *testing.T, status string) *st.IdTagInfo {
	t.Helper()

	statusValue := st.AuthorizationStatus(status)

	info, err := st.NewIdTagInfo(st.IdTagInfoFields{
		ExpiryDate:  nil,
		ParentIdTag: nil,
		Status:      statusValue,
	})
	if err != nil {
		if !isExpectedError(err) || statusValue.IsValid() {
			t.Fatalf("status %q: error = %v", status, err)
		}

		t.Skip("status is not an AuthorizationStatus")
	}

	return &info
}

// checkRejectedClass fails t unless err is an expected error and value
// prints as zero, the zero value of a class. A class with a list field is
// not comparable, so the check compares the String forms.
func checkRejectedClass(
	t *testing.T,
	value, zero fmt.Stringer,
	err error,
) {
	t.Helper()

	if !isExpectedError(err) {
		t.Fatalf(unexpectedErrorFormat, err)
	}

	if value.String() != zero.String() {
		t.Fatal(zeroOnErrorMessage)
	}
}
