//go:build fuzz

package testsfuzz

import (
	"testing"

	st "github.com/aasanchez/ocpp16types"
)

// The class fuzzers build each field with its own constructor, as a
// transport library does, and then call the class constructor. On an error
// the constructor must return the zero value and only *ValidationError
// values that wrap ErrInvalidValue or ErrEmptyValue.

func FuzzChargingSchedulePeriod(f *testing.F) {
	f.Add(0, "8.1", 3, true)
	f.Add(60, "8.15", 0, false)
	f.Add(-1, "8.123", -5, true)

	f.Fuzz(
		func(t *testing.T, start int, limitText string, phases int, hasPhases bool) {
			if len(limitText) > maxFuzzStringLen {
				t.Skip("input too large")
			}

			startPeriod, err := st.NewInteger(start)
			if err != nil {
				t.Skip("startPeriod is not an Integer")
			}

			limit, err := st.NewDecimal(limitText)
			if err != nil {
				t.Skip("limit is not a decimal")
			}

			fields := st.ChargingSchedulePeriodFields{
				StartPeriod: startPeriod,
				Limit:       limit,
			}

			if hasPhases {
				numberPhases, err := st.NewInteger(phases)
				if err != nil {
					t.Skip("numberPhases is not an Integer")
				}

				fields.NumberPhases = &numberPhases
			}

			period, err := st.NewChargingSchedulePeriod(fields)
			if err != nil {
				if !isExpectedError(err) ||
					period != (st.ChargingSchedulePeriod{}) {
					t.Fatalf("error = %v, period = %v", err, period)
				}

				if limit.FractionDigits() <= 1 {
					t.Fatalf(
						"limit %s has one fraction digit, error = %v",
						limit,
						err,
					)
				}

				return
			}

			if limit.FractionDigits() > 1 || period.Limit() != limit {
				t.Fatalf("limit %s accepted as %s", limit, period.Limit())
			}
		},
	)
}

func FuzzChargingSchedule(f *testing.F) {
	f.Add("A", 0, uint8(1), "6.1", true)
	f.Add("W", 10, uint8(3), "0.25", false)
	f.Add("kW", 0, uint8(0), "1", true)

	f.Fuzz(
		func(t *testing.T, unit string, firstStart int, count uint8, rateText string, hasRate bool) {
			if len(unit) > maxFuzzStringLen ||
				len(rateText) > maxFuzzStringLen {
				t.Skip("input too large")
			}

			startPeriod, err := st.NewInteger(firstStart)
			if err != nil {
				t.Skip("startPeriod is not an Integer")
			}

			periods := make([]st.ChargingSchedulePeriod, 0, int(count))

			for range int(count) {
				period, err := st.NewChargingSchedulePeriod(
					st.ChargingSchedulePeriodFields{
						StartPeriod: startPeriod,
						Limit:       st.Decimal{},
					},
				)
				if err != nil {
					t.Fatalf("NewChargingSchedulePeriod() error = %v", err)
				}

				periods = append(periods, period)
			}

			fields := st.ChargingScheduleFields{
				ChargingRateUnit:       st.ChargingRateUnitType(unit),
				ChargingSchedulePeriod: periods,
			}

			if hasRate {
				rate, err := st.NewDecimal(rateText)
				if err != nil {
					t.Skip("minChargingRate is not a decimal")
				}

				fields.MinChargingRate = &rate
			}

			schedule, err := st.NewChargingSchedule(fields)
			if err != nil {
				if !isExpectedError(err) ||
					schedule.String() != (st.ChargingSchedule{}).String() {
					t.Fatalf("error = %v, schedule = %v", err, schedule)
				}

				return
			}

			if !schedule.ChargingRateUnit().IsValid() || count == 0 ||
				firstStart != 0 {
				t.Fatalf("invalid schedule accepted: %v", schedule)
			}
		},
	)
}

func FuzzChargingProfile(f *testing.F) {
	f.Add("TxProfile", "Absolute", "", false, 0, true)
	f.Add("TxDefaultProfile", "Recurring", "Daily", true, 1, false)
	f.Add("Bogus", "Relative", "Weekly", true, -1, true)

	f.Fuzz(
		func(t *testing.T, purpose, kind, recurrency string, hasRecurrency bool, stackLevel int, hasTransaction bool) {
			if len(purpose)+len(kind)+len(recurrency) > maxFuzzStringLen {
				t.Skip("input too large")
			}

			level, err := st.NewInteger(stackLevel)
			if err != nil {
				t.Skip("stackLevel is not an Integer")
			}

			period, err := st.NewChargingSchedulePeriod(
				st.ChargingSchedulePeriodFields{},
			)
			if err != nil {
				t.Fatalf("NewChargingSchedulePeriod() error = %v", err)
			}

			schedule, err := st.NewChargingSchedule(st.ChargingScheduleFields{
				ChargingRateUnit:       st.ChargingRateUnitTypeA,
				ChargingSchedulePeriod: []st.ChargingSchedulePeriod{period},
			})
			if err != nil {
				t.Fatalf("NewChargingSchedule() error = %v", err)
			}

			fields := st.ChargingProfileFields{
				StackLevel:             level,
				ChargingProfilePurpose: st.ChargingProfilePurposeType(purpose),
				ChargingProfileKind:    st.ChargingProfileKindType(kind),
				ChargingSchedule:       schedule,
			}

			if hasRecurrency {
				recurrencyKind := st.RecurrencyKindType(recurrency)
				fields.RecurrencyKind = &recurrencyKind
			}

			if hasTransaction {
				fields.TransactionId = &st.Integer{}
			}

			profile, err := st.NewChargingProfile(fields)
			if err != nil {
				if !isExpectedError(err) ||
					profile.String() != (st.ChargingProfile{}).String() {
					t.Fatalf("error = %v, profile = %v", err, profile)
				}

				return
			}

			if stackLevel < 0 ||
				!profile.ChargingProfilePurpose().IsValid() ||
				!profile.ChargingProfileKind().IsValid() ||
				(hasTransaction && profile.ChargingProfilePurpose() != st.ChargingProfilePurposeTypeTxProfile) ||
				(hasRecurrency && profile.ChargingProfileKind() != st.ChargingProfileKindTypeRecurring) {
				t.Fatalf("invalid profile accepted: %v", profile)
			}
		},
	)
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
	f.Add("21 \xc2\xb0C", "Bogus", "Bogus", "Bogus", "L4", "Bogus", "Bogus")

	f.Fuzz(
		func(t *testing.T, value, context, format, measurand, phase, location, unit string) {
			if len(
				value,
			)+len(
				context,
			)+len(
				format,
			)+len(
				measurand,
			)+len(
				phase,
			)+len(
				location,
			)+len(
				unit,
			) > maxFuzzStringLen {
				t.Skip("input too large")
			}

			readingContext := st.ReadingContext(context)
			valueFormat := st.ValueFormat(format)
			measurandValue := st.Measurand(measurand)
			phaseValue := st.Phase(phase)
			locationValue := st.Location(location)
			unitValue := st.UnitOfMeasure(unit)

			sampledValue, err := st.NewSampledValue(st.SampledValueFields{
				Value:     value,
				Context:   &readingContext,
				Format:    &valueFormat,
				Measurand: &measurandValue,
				Phase:     &phaseValue,
				Location:  &locationValue,
				Unit:      &unitValue,
			})
			if err != nil {
				if !isExpectedError(err) ||
					sampledValue != (st.SampledValue{}) {
					t.Fatalf("error = %v, sampledValue = %v", err, sampledValue)
				}

				return
			}

			if sampledValue.Value() != value ||
				!sampledValue.Unit().IsValid() ||
				!sampledValue.Phase().IsValid() {
				t.Fatalf("invalid sampled value accepted: %v", sampledValue)
			}
		},
	)
}

func FuzzMeterValue(f *testing.F) {
	f.Add("2025-01-02T15:00:00Z", uint8(1))
	f.Add("2025-01-02T15:00:00+01:00", uint8(0))

	f.Fuzz(func(t *testing.T, timestampText string, count uint8) {
		if len(timestampText) > maxFuzzStringLen {
			t.Skip("input too large")
		}

		timestamp, err := st.NewDateTime(timestampText)
		if err != nil {
			t.Skip("timestamp is not a dateTime")
		}

		values := make([]st.SampledValue, int(count))

		meterValue, err := st.NewMeterValue(st.MeterValueFields{
			Timestamp:    timestamp,
			SampledValue: values,
		})
		if err != nil {
			if !isExpectedError(err) || count != 0 {
				t.Fatalf("count %d: error = %v", count, err)
			}

			return
		}

		if len(meterValue.SampledValue()) != int(count) {
			t.Fatalf(
				"SampledValue() has %d items, want %d",
				len(meterValue.SampledValue()),
				count,
			)
		}
	})
}

func FuzzAuthorizationData(f *testing.F) {
	f.Add("RFID-1", "Accepted", true)
	f.Add("", "", true)
	f.Add("RFID-2", "Bogus", false)

	f.Fuzz(func(t *testing.T, idTag, status string, hasInfo bool) {
		if len(idTag)+len(status) > maxFuzzStringLen {
			t.Skip("input too large")
		}

		ciString, err := st.NewCiString20Type(idTag)
		if err != nil {
			t.Skip("idTag is not a CiString20Type")
		}

		fields := st.AuthorizationDataFields{IdTag: st.NewIdToken(ciString)}

		statusValue := st.AuthorizationStatus(status)

		if hasInfo {
			info, err := st.NewIdTagInfo(
				st.IdTagInfoFields{Status: statusValue},
			)
			if err != nil {
				if !isExpectedError(err) || statusValue.IsValid() {
					t.Fatalf("status %q: error = %v", status, err)
				}

				t.Skip("status is not an AuthorizationStatus")
			}

			fields.IdTagInfo = &info
		}

		data, err := st.NewAuthorizationData(fields)
		if err != nil {
			t.Fatalf("NewAuthorizationData() error = %v", err)
		}

		if data.IdTag().String() != idTag ||
			(data.IdTagInfo() != nil) != hasInfo {
			t.Fatalf("NewAuthorizationData() = %v", data)
		}
	})
}

func FuzzKeyValue(f *testing.F) {
	f.Add("MeterInterval", true, "300", true)
	f.Add("", false, "", false)

	f.Fuzz(
		func(t *testing.T, keyText string, readonly bool, valueText string, hasValue bool) {
			if len(keyText)+len(valueText) > maxFuzzStringLen {
				t.Skip("input too large")
			}

			key, err := st.NewCiString50Type(keyText)
			if err != nil {
				t.Skip("key is not a CiString50Type")
			}

			fields := st.KeyValueFields{Key: key, Readonly: readonly}

			if hasValue {
				value, err := st.NewCiString500Type(valueText)
				if err != nil {
					t.Skip("value is not a CiString500Type")
				}

				fields.Value = &value
			}

			keyValue := st.NewKeyValue(fields)

			if keyValue.Key() != key || keyValue.Readonly() != readonly ||
				(keyValue.Value() != nil) != hasValue {
				t.Fatalf("NewKeyValue() = %v", keyValue)
			}
		},
	)
}
