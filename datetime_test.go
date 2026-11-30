package ocpp16types

import (
	"errors"
	"strings"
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
		{
			"positive offset",
			"2024-01-15T15:30:00+05:00",
			"2024-01-15T10:30:00Z",
		},
		{
			"negative offset",
			"2024-01-15T05:30:00-05:00",
			"2024-01-15T10:30:00Z",
		},
		{
			"half-hour offset",
			"2024-01-15T16:00:00+05:30",
			"2024-01-15T10:30:00Z",
		},
		{
			"offset crosses date",
			"2024-01-14T23:30:00-11:00",
			"2024-01-15T10:30:00Z",
		},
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
		"0000-01-01T00:00:00+01:00",
		"9999-12-31T23:59:59-01:00",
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

			validationErr := ValidationErrors(err)[firstIndex]
			if validationErr.Section != "" ||
				!strings.HasPrefix(validationErr.Rule, "package limit: ") {
				t.Errorf("want a package limit with no section, got %q (%q)",
					validationErr.Rule, validationErr.Section)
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
				t.Errorf(
					"value mismatch: want %q, got %q",
					input,
					dateTime.String(),
				)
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

func TestNewDateTime_LowerCaseLetters(t *testing.T) {
	t.Parallel()

	// RFC 3339 section 5.6 allows a lower case "t" and "z". String writes
	// them in upper case.
	tests := map[string]string{
		"2024-01-15t10:30:00Z":            "2024-01-15T10:30:00Z",
		"2024-01-15T10:30:00z":            "2024-01-15T10:30:00Z",
		"2024-01-15t10:30:00z":            "2024-01-15T10:30:00Z",
		"2024-01-15t10:30:00.5z":          "2024-01-15T10:30:00.5Z",
		"2024-01-15t15:30:00+05:00":       "2024-01-15T10:30:00Z",
		"2024-01-15t10:30:00.1000000000z": "2024-01-15T10:30:00.1Z",
	}

	for input, want := range tests {
		t.Run(input, func(t *testing.T) {
			t.Parallel()

			dateTime, err := NewDateTime(input)
			if err != nil {
				t.Fatalf(errUnexpectedFmt, err)
			}

			if got := dateTime.String(); got != want {
				t.Errorf(ErrorMethodMismatch, "DateTime.String()", got, want)
			}
		})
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
		"2024-01-15x10:30:00Z",
		"2024-01-15T10:30:00x",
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

	inputs := []string{
		"2016-12-31T23:59:60Z",
		"2015-06-30T23:59:60.5Z",
		"2017-01-01T00:59:60+01:00",
		"2024-01-15T23:59:60Z",
		"2016-12-30T23:59:60Z",
		"9999-12-31T23:59:60Z",
	}

	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			t.Parallel()

			_, err := NewDateTime(input)

			requireInvalidDateTime(t, err)

			section := ValidationErrors(err)[firstIndex].Section
			if section != "" {
				t.Errorf("package limit has no spec section, got %q", section)
			}
		})
	}
}

// TestNewDateTime_RangeBeforePackageLimit checks that a value with a field
// out of range gets the range error of section 3.15, not a package limit,
// even when it also has second 60 or a fraction finer than a nanosecond.
func TestNewDateTime_RangeBeforePackageLimit(t *testing.T) {
	t.Parallel()

	inputs := []string{
		"2024-99-99T99:99:60Z",
		"2024-02-30T23:59:60Z",
		"2024-13-01T23:59:60Z",
		"2024-99-99T99:99:00.1234567891Z",
		"2024-02-30T10:30:00.1234567891Z",
		// Second 60 is a leap second only at 23:59 UTC (RFC 3339 5.7).
		"2016-12-31T10:30:60Z",
		"2016-12-31T23:59:60+01:00",
		"2016-12-31T23:58:60Z",
	}

	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			t.Parallel()

			_, err := NewDateTime(input)

			requireInvalidDateTime(t, err)

			validationErr := ValidationErrors(err)[firstIndex]
			if validationErr.Section != dateTimeSection {
				t.Errorf("want section %q, got %q",
					dateTimeSection, validationErr.Section)
			}

			if strings.HasPrefix(validationErr.Rule, "package limit") {
				t.Errorf("want a range rule, got %q", validationErr.Rule)
			}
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
		{
			"2024-01-15T10:30:00.1234567890000Z",
			"2024-01-15T10:30:00.123456789Z",
		},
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

// requireInvalidDateTime fails the test unless err is one *ValidationError
// for the type dateTime that wraps ErrInvalidValue.
func requireInvalidDateTime(t *testing.T, err error) {
	t.Helper()

	found := ValidationErrors(err)
	if len(found) != oneItem {
		t.Fatalf("ValidationErrors(%v) has %d errors, want 1", err, len(found))
	}

	if found[firstIndex].Type != dateTimeType ||
		!errors.Is(err, ErrInvalidValue) {
		t.Fatalf("want a dateTime ErrInvalidValue, got %v", err)
	}
}

// TestNewDateTime_ProfileErrorsCiteSection checks that every error of the
// RFC 3339 profile names the profile as package policy and cites section
// 3.15, the section that the profile implements.
func TestNewDateTime_ProfileErrorsCiteSection(t *testing.T) {
	t.Parallel()

	for _, input := range []string{
		"2024-1-01T00:00:00Z",       // shape
		"2024-13-01T00:00:00Z",      // range
		"2024-01-01T00:00:00+24:00", // offset
	} {
		_, err := NewDateTime(input)

		found := ValidationErrors(err)
		if len(found) != oneItem {
			t.Fatalf(
				"NewDateTime(%q): %d errors, want 1: %v",
				input,
				len(found),
				err,
			)
		}

		if found[firstIndex].Section != dateTimeSection {
			t.Errorf(
				"NewDateTime(%q): Section = %q, want %q",
				input,
				found[firstIndex].Section,
				dateTimeSection,
			)
		}

		if !strings.HasPrefix(found[firstIndex].Rule, dateTimeProfile+": ") {
			t.Errorf(
				"NewDateTime(%q): Rule = %q, want prefix %q",
				input,
				found[firstIndex].Rule,
				dateTimeProfile,
			)
		}
	}
}
