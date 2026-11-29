//go:build fuzz

package testsfuzz

import (
	"regexp"
	"testing"
	"time"

	st "github.com/aasanchez/ocpp16types"
)

// dateTimeShape is the RFC 3339 date-time shape that NewDateTime accepts.
// It is written as a regular expression so the fuzzer checks the hand
// written shape check in NewDateTime against an independent rule.
var dateTimeShape = regexp.MustCompile(
	`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}` +
		`(\.[0-9]+)?(Z|[+-][0-9]{2}:[0-9]{2})$`,
)

func FuzzDateTime(f *testing.F) {
	f.Add("")
	f.Add("2024-01-15T10:30:00Z")
	f.Add("2024-01-15T10:30:00+05:00")
	f.Add("2024-01-15T10:30:00.123456789Z")
	f.Add("2024-01-15T05:30:00-05:00")
	f.Add("0000-01-01T00:30:00+01:00")
	f.Add("2024-01-15T10:30:00+24:00")
	f.Add("2024-01-15T10:30:00+01:60")
	f.Add("9999-12-31T23:30:00-01:00")
	f.Add("not-a-date")
	f.Add("2024-13-01T00:00:00Z")
	f.Add("2024-01-15T1:30:00Z")
	f.Add("2024-01-15T10:30:00,123Z")
	f.Add("2024-01-15T10:30:00.Z")
	f.Add("2016-12-31T23:59:60Z")
	f.Add("2016-12-31T10:30:60Z")
	f.Add("2024-01-15T10:30:00.1234567890000Z")
	f.Add("2024-01-15T10:30:00.1234567891Z")

	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > maxFuzzStringLen {
			t.Skip("input too large")
		}

		dt, err := st.NewDateTime(s)
		if err != nil {
			if !isExpectedError(err) {
				t.Fatalf(
					"unexpected error: %v",
					err,
				)
			}

			var zero st.DateTime
			if dt != zero {
				t.Fatal(
					"expected zero value on error",
				)
			}

			return
		}

		if !dateTimeShape.MatchString(s) {
			t.Fatalf("accepted %q, which is not RFC 3339", s)
		}

		str := dt.String()
		if len(str) == 0 {
			t.Fatal(
				"String() returned empty",
			)
		}

		dt2, err := st.NewDateTime(str)
		if err != nil {
			t.Fatalf(
				"round-trip failed: %v",
				err,
			)
		}

		if dt != dt2 {
			t.Fatalf(
				"round-trip mismatch: %v != %v",
				dt, dt2,
			)
		}
	})
}

func FuzzDateTimeFromTime(f *testing.F) {
	f.Add(int64(0), int64(0), 0)
	f.Add(int64(1705314600), int64(123456789), 5*60*60)
	f.Add(int64(-62167219200), int64(0), 0)
	f.Add(int64(253402300799), int64(999999999), -60)
	f.Add(int64(253402300800), int64(0), 0)

	f.Fuzz(func(t *testing.T, sec, nsec int64, offset int) {
		zone := time.FixedZone("fuzz", offset%(24*60*60))
		value := time.Unix(sec, nsec).In(zone)

		dt, err := st.NewDateTimeFromTime(value)
		if err != nil {
			if !isExpectedError(err) {
				t.Fatalf("unexpected error: %v", err)
			}

			return
		}

		if !dt.Value().Equal(value) {
			t.Fatalf("instant changed: %v != %v", dt.Value(), value)
		}

		dt2, err := st.NewDateTime(dt.String())
		if err != nil {
			t.Fatalf("round-trip failed: %v", err)
		}

		if dt != dt2 {
			t.Fatalf("round-trip mismatch: %v != %v", dt, dt2)
		}
	})
}
