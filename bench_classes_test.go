//go:build !functional && !integration

package ocpp16types_test

import (
	"testing"

	st "github.com/evcorehq/ocpp16types"
)

// Benchmarks of the class constructors and getters. Each one builds its
// fields once, outside the timed loop, with the field constructors.

const (
	benchPeriodCount  = 4
	benchSampledCount = 50
	// benchPeriodStep is the startPeriod step between two periods, in
	// seconds.
	benchPeriodStep = 600
	// benchDuration is a schedule duration of one hour, in seconds.
	benchDuration = 3600
	// benchTransactionId is the transactionId of the profile.
	benchTransactionId = 42
	// benchProfileId is the chargingProfileId of the profile.
	benchProfileId = 1
	// benchZero is the stackLevel and the first startPeriod.
	benchZero = 0
	// benchPhases is the numberPhases of a three-phase period.
	benchPhases = 3
	// benchInvalidStackLevel is a stackLevel below the minimum of 0.
	benchInvalidStackLevel = -1
)

func mustInteger(b *testing.B, value int) st.Integer {
	b.Helper()

	integer, err := st.NewInteger(value)
	if err != nil {
		b.Fatal(err)
	}

	return integer
}

func mustDecimal(b *testing.B, text string) st.Decimal {
	b.Helper()

	decimal, err := st.NewDecimal(text)
	if err != nil {
		b.Fatal(err)
	}

	return decimal
}

func mustDateTime(b *testing.B) st.DateTime {
	b.Helper()

	dateTime, err := st.NewDateTime(sampleTimestamp)
	if err != nil {
		b.Fatal(err)
	}

	return dateTime
}

func benchPeriods(b *testing.B, count int) []st.ChargingSchedulePeriod {
	b.Helper()

	periods := make([]st.ChargingSchedulePeriod, count)

	for index := range count {
		period, err := st.NewChargingSchedulePeriod(
			st.ChargingSchedulePeriodFields{
				StartPeriod:  mustInteger(b, index*benchPeriodStep),
				Limit:        mustDecimal(b, "16.5"),
				NumberPhases: nil,
			},
		)
		if err != nil {
			b.Fatal(err)
		}

		periods[index] = period
	}

	return periods
}

func benchScheduleFields(b *testing.B) st.ChargingScheduleFields {
	b.Helper()

	duration := mustInteger(b, benchDuration)
	start := mustDateTime(b)
	rate := mustDecimal(b, "6.1")

	return st.ChargingScheduleFields{
		Duration:               &duration,
		StartSchedule:          &start,
		ChargingRateUnit:       st.ChargingRateUnitTypeW,
		ChargingSchedulePeriod: benchPeriods(b, benchPeriodCount),
		MinChargingRate:        &rate,
	}
}

func benchProfileFields(b *testing.B) st.ChargingProfileFields {
	b.Helper()

	schedule, err := st.NewChargingSchedule(benchScheduleFields(b))
	if err != nil {
		b.Fatal(err)
	}

	transactionId := mustInteger(b, benchTransactionId)
	recurrency := st.RecurrencyKindTypeDaily
	validFrom := mustDateTime(b)
	validTo := mustDateTime(b)

	return st.ChargingProfileFields{
		ChargingProfileId:      mustInteger(b, benchProfileId),
		TransactionId:          &transactionId,
		StackLevel:             mustInteger(b, benchZero),
		ChargingProfilePurpose: st.ChargingProfilePurposeTypeTxProfile,
		ChargingProfileKind:    st.ChargingProfileKindTypeRecurring,
		RecurrencyKind:         &recurrency,
		ValidFrom:              &validFrom,
		ValidTo:                &validTo,
		ChargingSchedule:       schedule,
	}
}

func benchSampledValueFields() st.SampledValueFields {
	context := st.ReadingContextSamplePeriodic
	format := st.ValueFormatRaw
	measurand := st.MeasurandEnergyActiveImportRegister
	phase := st.PhaseL1
	location := st.LocationOutlet
	unit := st.UnitOfMeasureKWh

	return st.SampledValueFields{
		Value:     "1234.5",
		Context:   &context,
		Format:    &format,
		Measurand: &measurand,
		Phase:     &phase,
		Location:  &location,
		Unit:      &unit,
	}
}

func BenchmarkNewChargingSchedulePeriod(b *testing.B) {
	b.ReportAllocs()

	phases := mustInteger(b, benchPhases)
	fields := st.ChargingSchedulePeriodFields{
		StartPeriod:  mustInteger(b, benchZero),
		Limit:        mustDecimal(b, "16.5"),
		NumberPhases: &phases,
	}

	for b.Loop() {
		_, err := st.NewChargingSchedulePeriod(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewChargingSchedule(b *testing.B) {
	b.ReportAllocs()

	fields := benchScheduleFields(b)

	for b.Loop() {
		_, err := st.NewChargingSchedule(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewChargingProfile_AllOptionals(b *testing.B) {
	b.ReportAllocs()

	fields := benchProfileFields(b)

	for b.Loop() {
		_, err := st.NewChargingProfile(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewChargingProfile_EveryRuleFails(b *testing.B) {
	b.ReportAllocs()

	fields := benchProfileFields(b)
	fields.StackLevel = mustInteger(b, benchInvalidStackLevel)
	fields.ChargingProfilePurpose = "Bogus"
	fields.ChargingProfileKind = "Bogus"
	fields.ChargingSchedule = st.ChargingSchedule{}

	for b.Loop() {
		_, err := st.NewChargingProfile(fields)
		if err == nil {
			b.Fatal("error = nil, want errors")
		}
	}
}

func BenchmarkNewSampledValue_Minimal(b *testing.B) {
	b.ReportAllocs()

	fields := st.SampledValueFields{
		Value:     "1234.5",
		Context:   nil,
		Format:    nil,
		Measurand: nil,
		Phase:     nil,
		Location:  nil,
		Unit:      nil,
	}

	for b.Loop() {
		_, err := st.NewSampledValue(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewSampledValue_AllOptionals(b *testing.B) {
	b.ReportAllocs()

	fields := benchSampledValueFields()

	for b.Loop() {
		_, err := st.NewSampledValue(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewMeterValue_ManySampled(b *testing.B) {
	b.ReportAllocs()

	sampledValue, err := st.NewSampledValue(benchSampledValueFields())
	if err != nil {
		b.Fatal(err)
	}

	values := make([]st.SampledValue, benchSampledCount)
	for i := range values {
		values[i] = sampledValue
	}

	fields := st.MeterValueFields{
		Timestamp:    mustDateTime(b),
		SampledValue: values,
	}

	for b.Loop() {
		_, err := st.NewMeterValue(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewAuthorizationData_WithIdTagInfo(b *testing.B) {
	b.ReportAllocs()

	ciString, err := st.NewCiString20Type(ciStringSample)
	if err != nil {
		b.Fatal(err)
	}

	info, err := st.NewIdTagInfo(st.IdTagInfoFields{
		ExpiryDate:  nil,
		ParentIdTag: nil,
		Status:      st.AuthorizationStatusAccepted,
	})
	if err != nil {
		b.Fatal(err)
	}

	fields := st.AuthorizationDataFields{
		IdTag:     st.NewIdToken(ciString),
		IdTagInfo: &info,
	}

	for b.Loop() {
		_, err := st.NewAuthorizationData(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewKeyValue_WithValue(b *testing.B) {
	b.ReportAllocs()

	key, err := st.NewCiString50Type("HeartbeatInterval")
	if err != nil {
		b.Fatal(err)
	}

	value, err := st.NewCiString500Type("60")
	if err != nil {
		b.Fatal(err)
	}

	fields := st.KeyValueFields{Key: key, Readonly: false, Value: &value}

	for b.Loop() {
		_ = st.NewKeyValue(fields)
	}
}

func BenchmarkChargingProfileGetters_Copy(b *testing.B) {
	b.ReportAllocs()

	profile, err := st.NewChargingProfile(benchProfileFields(b))
	if err != nil {
		b.Fatal(err)
	}

	for b.Loop() {
		_ = profile.TransactionId()
		_ = profile.RecurrencyKind()
		_ = profile.ValidFrom()
		_ = profile.ValidTo()
	}
}

func BenchmarkChargingSchedulePeriodGetter(b *testing.B) {
	b.ReportAllocs()

	schedule, err := st.NewChargingSchedule(benchScheduleFields(b))
	if err != nil {
		b.Fatal(err)
	}

	for b.Loop() {
		_ = schedule.ChargingSchedulePeriod()
	}
}
