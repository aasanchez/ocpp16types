//go:build bench

package benchmark

import (
	"testing"

	st "github.com/aasanchez/ocpp16types"
)

// Benchmarks of the class constructors and getters. Each one builds its
// fields once, outside the timed loop, with the field constructors.

const (
	benchPeriodCount  = 4
	benchSampledCount = 50
)

var (
	sinkInteger    *st.Integer
	sinkDateTime   *st.DateTime
	sinkRecurrency *st.RecurrencyKindType
	sinkPeriods    []st.ChargingSchedulePeriod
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

func mustDateTime(b *testing.B, text string) st.DateTime {
	b.Helper()

	dateTime, err := st.NewDateTime(text)
	if err != nil {
		b.Fatal(err)
	}

	return dateTime
}

func benchPeriods(b *testing.B, count int) []st.ChargingSchedulePeriod {
	b.Helper()

	periods := make([]st.ChargingSchedulePeriod, 0, count)

	for i := range count {
		period, err := st.NewChargingSchedulePeriod(
			st.ChargingSchedulePeriodFields{
				StartPeriod: mustInteger(b, i*600),
				Limit:       mustDecimal(b, "16.5"),
			},
		)
		if err != nil {
			b.Fatal(err)
		}

		periods = append(periods, period)
	}

	return periods
}

func benchScheduleFields(b *testing.B) st.ChargingScheduleFields {
	b.Helper()

	duration := mustInteger(b, 3600)
	start := mustDateTime(b, sampleTimestamp)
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

	transactionId := mustInteger(b, 42)
	recurrency := st.RecurrencyKindTypeDaily
	from := mustDateTime(b, sampleTimestamp)
	to := mustDateTime(b, sampleTimestamp)

	return st.ChargingProfileFields{
		ChargingProfileId:      mustInteger(b, 1),
		TransactionId:          &transactionId,
		StackLevel:             mustInteger(b, 0),
		ChargingProfilePurpose: st.ChargingProfilePurposeTypeTxProfile,
		ChargingProfileKind:    st.ChargingProfileKindTypeRecurring,
		RecurrencyKind:         &recurrency,
		ValidFrom:              &from,
		ValidTo:                &to,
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

	phases := mustInteger(b, 3)
	fields := st.ChargingSchedulePeriodFields{
		StartPeriod:  mustInteger(b, 0),
		Limit:        mustDecimal(b, "16.5"),
		NumberPhases: &phases,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := st.NewChargingSchedulePeriod(fields); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewChargingSchedule(b *testing.B) {
	b.ReportAllocs()

	fields := benchScheduleFields(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := st.NewChargingSchedule(fields); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewChargingProfile_AllOptionals(b *testing.B) {
	b.ReportAllocs()

	fields := benchProfileFields(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := st.NewChargingProfile(fields); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewChargingProfile_EveryRuleFails(b *testing.B) {
	b.ReportAllocs()

	fields := benchProfileFields(b)
	fields.StackLevel = mustInteger(b, -1)
	fields.ChargingProfilePurpose = "Bogus"
	fields.ChargingProfileKind = "Bogus"
	fields.ChargingSchedule = st.ChargingSchedule{}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := st.NewChargingProfile(fields); err == nil {
			b.Fatal("error = nil, want errors")
		}
	}
}

func BenchmarkNewSampledValue_Minimal(b *testing.B) {
	b.ReportAllocs()

	fields := st.SampledValueFields{Value: "1234.5"}

	for i := 0; i < b.N; i++ {
		if _, err := st.NewSampledValue(fields); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewSampledValue_AllOptionals(b *testing.B) {
	b.ReportAllocs()

	fields := benchSampledValueFields()

	for i := 0; i < b.N; i++ {
		if _, err := st.NewSampledValue(fields); err != nil {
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
		Timestamp:    mustDateTime(b, sampleTimestamp),
		SampledValue: values,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := st.NewMeterValue(fields); err != nil {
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
		Status: st.AuthorizationStatusAccepted,
	})
	if err != nil {
		b.Fatal(err)
	}

	fields := st.AuthorizationDataFields{
		IdTag:     st.NewIdToken(ciString),
		IdTagInfo: &info,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := st.NewAuthorizationData(fields); err != nil {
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

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = st.NewKeyValue(fields)
	}
}

func BenchmarkChargingProfileGetters_Copy(b *testing.B) {
	b.ReportAllocs()

	profile, err := st.NewChargingProfile(benchProfileFields(b))
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkInteger = profile.TransactionId()
		sinkRecurrency = profile.RecurrencyKind()
		sinkDateTime = profile.ValidFrom()
		sinkDateTime = profile.ValidTo()
	}
}

func BenchmarkChargingSchedulePeriodGetter(b *testing.B) {
	b.ReportAllocs()

	schedule, err := st.NewChargingSchedule(benchScheduleFields(b))
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkPeriods = schedule.ChargingSchedulePeriod()
	}
}
