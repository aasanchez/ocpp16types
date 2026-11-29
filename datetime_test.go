package ocpp16types

import (
	"errors"
	"testing"
	"time"
)

// testTimestamp is a valid RFC3339 UTC timestamp used across test files.
const testTimestamp = "2024-01-15T10:30:00Z"

func TestNewDateTime(t *testing.T) {
	t.Parallel()

	input := testTimestamp

	dateTime, err := NewDateTime(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if dateTime.String() != input {
		t.Errorf("value mismatch: want %q, got %q", input, dateTime.String())
	}
}

func TestNewDateTime_Empty(t *testing.T) {
	t.Parallel()

	_, err := NewDateTime("")
	if err == nil {
		t.Fatal("empty string should return error, got nil")
	}

	if !errors.Is(err, ErrEmptyValue) {
		t.Errorf("expected ErrEmptyValue, got: %v", err)
	}
}

func TestNewDateTime_InvalidFormat(t *testing.T) {
	t.Parallel()

	_, err := NewDateTime(testNotADate)
	if err == nil {
		t.Fatal("invalid format should return error, got nil")
	}

	if !errors.Is(err, ErrInvalidValue) {
		t.Errorf("expected ErrInvalidValue, got: %v", err)
	}
}

func TestNewDateTime_Offsets(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"UTC Z", "2024-01-15T10:30:00Z", "2024-01-15T10:30:00Z"},
		{"zero offset", "2024-01-15T10:30:00+00:00", "2024-01-15T10:30:00Z"},
		{"positive offset", "2024-01-15T15:30:00+05:00", "2024-01-15T10:30:00Z"},
		{"negative offset", "2024-01-15T05:30:00-05:00", "2024-01-15T10:30:00Z"},
		{"half-hour offset", "2024-01-15T16:00:00+05:30", "2024-01-15T10:30:00Z"},
		{"offset crosses date", "2024-01-14T23:30:00-11:00", "2024-01-15T10:30:00Z"},
		{
			"fractional seconds with offset",
			"2024-01-15T12:30:00.123+02:00",
			"2024-01-15T10:30:00.123Z",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			dateTime, err := NewDateTime(test.input)
			if err != nil {
				t.Fatalf(errUnexpectedFmt, err)
			}

			if got := dateTime.String(); got != test.want {
				t.Errorf("value mismatch: want %q, got %q", test.want, got)
			}

			if dateTime.Value().Location() != time.UTC {
				t.Errorf(
					"location mismatch: want UTC, got %v",
					dateTime.Value().Location(),
				)
			}
		})
	}
}

func TestNewDateTime_SameInstant(t *testing.T) {
	t.Parallel()

	utc, err := NewDateTime("2024-01-15T10:30:00Z")
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	offset, err := NewDateTime("2024-01-15T11:30:00+01:00")
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if utc != offset {
		t.Errorf("want equal values, got %v and %v", utc, offset)
	}
}

func TestNewDateTime_YearOutOfRange(t *testing.T) {
	t.Parallel()

	inputs := []string{
		"0000-01-01T00:30:00+01:00",
		"9999-12-31T23:30:00-01:00",
	}

	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			t.Parallel()

			_, err := NewDateTime(input)
			if err == nil {
				t.Fatal("out-of-range year should return error, got nil")
			}

			if !errors.Is(err, ErrInvalidValue) {
				t.Errorf("expected ErrInvalidValue, got: %v", err)
			}
		})
	}
}

func TestNewDateTime_OffsetOutOfRange(t *testing.T) {
	t.Parallel()

	inputs := []string{
		"2024-01-15T10:30:00+24:00",
		"2024-01-15T10:30:00-24:00",
		"2024-01-15T10:30:00+01:60",
		"2024-01-15T10:30:00-01:60",
	}

	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			t.Parallel()

			_, err := NewDateTime(input)
			if err == nil {
				t.Fatal("out-of-range offset should return error, got nil")
			}

			if !errors.Is(err, ErrInvalidValue) {
				t.Errorf("expected ErrInvalidValue, got: %v", err)
			}
		})
	}
}

func TestNewDateTime_OffsetLimits(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input string
		want  string
	}{
		{"2024-01-15T23:59:00+23:59", "2024-01-15T00:00:00Z"},
		{"2024-01-14T00:01:00-23:59", "2024-01-15T00:00:00Z"},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()

			dateTime, err := NewDateTime(test.input)
			if err != nil {
				t.Fatalf(errUnexpectedFmt, err)
			}

			if got := dateTime.String(); got != test.want {
				t.Errorf("value mismatch: want %q, got %q", test.want, got)
			}
		})
	}
}

func TestNewDateTime_YearLimits(t *testing.T) {
	t.Parallel()

	inputs := []string{
		"0000-01-01T00:00:00Z",
		"9999-12-31T23:59:59Z",
	}

	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			t.Parallel()

			dateTime, err := NewDateTime(input)
			if err != nil {
				t.Fatalf(errUnexpectedFmt, err)
			}

			if dateTime.String() != input {
				t.Errorf("value mismatch: want %q, got %q", input, dateTime.String())
			}
		})
	}
}

func TestDateTime_Value(t *testing.T) {
	t.Parallel()

	input := testTimestamp

	dateTime, err := NewDateTime(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if dateTime.Value().IsZero() {
		t.Error("DateTime.Value() is zero, want non-zero")
	}
}

func TestDateTime_String(t *testing.T) {
	t.Parallel()

	input := testTimestamp

	dateTime, err := NewDateTime(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	output := dateTime.String()

	if output != input {
		t.Errorf("value mismatch: want %q, got %q", input, output)
	}
}

func TestNewDateTime_StrictShape(t *testing.T) {
	t.Parallel()

	inputs := []string{
		"2024-01-15T1:30:00Z",
		"2024-01-15T10:3:00Z",
		"2024-01-15T10:30:0Z",
		"2024-1-15T10:30:00Z",
		"2024-01-5T10:30:00Z",
		"24-01-15T10:30:00Z",
		"+2024-01-15T10:30:00Z",
		"2024-01-15T10:30:00,123Z",
		"2024-01-15T10:30:00.Z",
		"2024-01-15T10:30:00.123",
		"2024-01-15T10:30:00",
		"2024-01-15 10:30:00Z",
		"2024-01-15t10:30:00Z",
		"2024-01-15T10:30:00z",
		"2024-01-15T10:30:00+0100",
		"2024-01-15T10:30:00+01",
		"2024-01-15T10:30:00+1:00",
		"2024-01-15T10:30:00+01:00Z",
		"2024-01-15T10:30:00ZZ",
		"20240115T103000Z",
		"2024-01-15T10:30Z",
		"２024-01-15T10:30:00Z",
	}

	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			t.Parallel()

			_, err := NewDateTime(input)

			requireInvalidDateTime(t, err)
		})
	}
}

func TestNewDateTime_FieldOutOfRange(t *testing.T) {
	t.Parallel()

	inputs := []string{
		"2024-13-01T00:00:00Z",
		"2024-00-01T00:00:00Z",
		"2023-02-29T00:00:00Z",
		"2024-01-32T00:00:00Z",
		"2024-01-15T24:00:00Z",
		"2024-01-15T10:60:00Z",
		"2024-01-15T10:30:61Z",
	}

	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			t.Parallel()

			_, err := NewDateTime(input)

			requireInvalidDateTime(t, err)
		})
	}
}

func TestNewDateTime_LeapSecond(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input string
		want  string
	}{
		{"2016-12-31T23:59:60Z", "2017-01-01T00:00:00Z"},
		{"2015-06-30T23:59:60.5Z", "2015-07-01T00:00:00.5Z"},
		{"2017-01-01T00:59:60+01:00", "2017-01-01T00:00:00Z"},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()

			dateTime, err := NewDateTime(test.input)
			if err != nil {
				t.Fatalf(errUnexpectedFmt, err)
			}

			if got := dateTime.String(); got != test.want {
				t.Errorf("value mismatch: want %q, got %q", test.want, got)
			}
		})
	}
}

func TestNewDateTime_LeapSecondNotAtEndOfDay(t *testing.T) {
	t.Parallel()

	inputs := []string{
		"2016-12-31T10:30:60Z",
		"2016-12-31T23:59:60+01:00",
		"9999-12-31T23:59:60Z",
	}

	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			t.Parallel()

			_, err := NewDateTime(input)

			requireInvalidDateTime(t, err)
		})
	}
}

func TestNewDateTime_LongFraction(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input string
		want  string
	}{
		{"2024-01-15T10:30:00.123456789Z", "2024-01-15T10:30:00.123456789Z"},
		{"2024-01-15T10:30:00.1234567890000Z", "2024-01-15T10:30:00.123456789Z"},
		{"2024-01-15T10:30:00.000000000000Z", "2024-01-15T10:30:00Z"},
		{"2024-01-15T10:30:00.1000000000+01:00", "2024-01-15T09:30:00.1Z"},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()

			dateTime, err := NewDateTime(test.input)
			if err != nil {
				t.Fatalf(errUnexpectedFmt, err)
			}

			if got := dateTime.String(); got != test.want {
				t.Errorf("value mismatch: want %q, got %q", test.want, got)
			}
		})
	}
}

func TestNewDateTime_FractionFinerThanNanosecond(t *testing.T) {
	t.Parallel()

	inputs := []string{
		"2024-01-15T10:30:00.1234567891Z",
		"2024-01-15T10:30:00.0000000000001Z",
	}

	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			t.Parallel()

			_, err := NewDateTime(input)

			requireInvalidDateTime(t, err)
		})
	}
}

func TestNewDateTimeFromTime(t *testing.T) {
	t.Parallel()

	zone := time.FixedZone("UTC+5", 5*60*60)
	value := time.Date(2024, 1, 15, 15, 30, 0, 123000000, zone)

	dateTime, err := NewDateTimeFromTime(value)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if got, want := dateTime.String(), "2024-01-15T10:30:00.123Z"; got != want {
		t.Errorf("value mismatch: want %q, got %q", want, got)
	}

	if !dateTime.Value().Equal(value) {
		t.Errorf("instant changed: want %v, got %v", value, dateTime.Value())
	}

	parsed, err := NewDateTime(dateTime.String())
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if parsed != dateTime {
		t.Errorf("want equal values, got %v and %v", parsed, dateTime)
	}
}

func TestNewDateTimeFromTime_Monotonic(t *testing.T) {
	t.Parallel()

	now := time.Now()

	fromTime, err := NewDateTimeFromTime(now)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	parsed, err := NewDateTime(fromTime.String())
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if parsed != fromTime {
		t.Errorf("want equal values, got %v and %v", parsed, fromTime)
	}
}

func TestNewDateTimeFromTime_YearOutOfRange(t *testing.T) {
	t.Parallel()

	inputs := []time.Time{
		time.Date(-1, 12, 31, 23, 0, 0, 0, time.UTC),
		time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(0, 1, 1, 0, 30, 0, 0, time.FixedZone("UTC+1", 60*60)),
	}

	for _, input := range inputs {
		t.Run(input.String(), func(t *testing.T) {
			t.Parallel()

			_, err := NewDateTimeFromTime(input)

			requireInvalidDateTime(t, err)
		})
	}
}

// requireInvalidDateTime fails the test unless err is one *ValidationError
// for the type dateTime that wraps ErrInvalidValue.
func requireInvalidDateTime(t *testing.T, err error) {
	t.Helper()

	found := ValidationErrors(err)
	if len(found) != 1 {
		t.Fatalf("ValidationErrors(%v) has %d errors, want 1", err, len(found))
	}

	if found[0].Type != dateTimeType || !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("want a dateTime ErrInvalidValue, got %v", err)
	}
}
