package ocpp16types

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*DateTime)(nil)

const (
	// dateTimeType is the spec name of the field type dateTime.
	dateTimeType = "dateTime"
	// dateTimeRule and dateTimeSection are the rule on dateTime values.
	dateTimeRule    = "Implementations MUST use ISO 8601 date time notation"
	dateTimeSection = "3.15"
	// minDateTimeYear and maxDateTimeYear are the years that an RFC 3339
	// timestamp can hold: the full-date has a four-digit year.
	minDateTimeYear = 0
	maxDateTimeYear = 9999
	// offsetLength is the length of an RFC 3339 numeric offset, "+hh:mm".
	offsetLength = 6
	// maxOffsetHour and maxOffsetMinute are the largest offset parts that
	// RFC 3339 allows (time-numoffset uses time-hour and time-minute).
	maxOffsetHour   = 23
	maxOffsetMinute = 59
	// dateTimeLayout is the fixed start of an RFC 3339 date-time, where d
	// is a digit. secondsEnd is its length.
	dateTimeLayout = "dddd-dd-ddTdd:dd:dd"
	secondsEnd     = len(dateTimeLayout)
	// minDateTimeLength is the shortest RFC 3339 date-time, with "Z".
	minDateTimeLength = secondsEnd + 1
	// maxFractionLength is the number of fraction digits that time.Time
	// holds (nanoseconds).
	maxFractionLength = 1 + 9
	// leapSecond is second 60, which ISO 8601 and RFC 3339 allow for a
	// leap second; lastSecond, lastMinute and lastHour are the last second
	// of a UTC day.
	leapSecond = "60"
	lastSecond = "59"
	lastMinute = 59
	lastHour   = 23
)

// DateTime is an OCPP 1.6 dateTime value: a point in time written in
// ISO 8601 date time notation.
//
// OCPP 1.6 section 3.15 (Time notations, normative) says: "Implementations
// MUST use ISO 8601 date time notation. Message receivers must be able to
// handle fractional seconds and time zone offsets (another implementation
// might use them)."
//
// OCPP 1.6 section 3.14 (Time zones, informative) says: "OCPP does not
// prescribe the use of a specific time zone for time values. However, it
// is strongly recommended to use UTC for all time values".
//
// DateTime therefore accepts any time zone offset and stores the value in
// UTC. The point in time does not change; only the original offset is not
// kept. String always returns the UTC form.
//
// Spec: OCPP 1.6 Edition 2, section 3.14 Time zones and section 3.15 Time
// notations. Chapter 7 uses dateTime for fields such as expiryDate (7.27),
// validFrom and validTo (7.8), startSchedule (7.13) and timestamp (7.33).
type DateTime struct {
	value time.Time
}

// NewDateTime creates a DateTime from an RFC 3339 string, the ISO 8601
// profile that OCPP 1.6 implementations use (section 3.15). The official
// OCPP 1.6 JSON schemas use the same profile for every dateTime field
// (format "date-time"). Section 3.15 says receivers "must be able to handle
// fractional seconds and time zone offsets", so NewDateTime accepts both.
//
// The input must have exactly this shape:
//
//	YYYY-MM-DDThh:mm:ss[.fraction](Z|+hh:mm|-hh:mm)
//
// Every field has its full number of digits ("T1:30:00" is rejected), the
// letters T and Z are upper case, and the fraction uses a dot and has at
// least one digit. Examples: "2024-01-15T10:30:00Z",
// "2024-01-15T10:30:00.123Z" and "2024-01-15T15:30:00+05:00".
//
// NewDateTime stores one canonical form of the same point in time:
//   - The value is converted to UTC.
//   - A leap second, "23:59:60" (ISO 8601 and RFC 3339 allow it), is stored
//     as the next second, 00:00:00 of the next day in UTC, because
//     time.Time has no leap seconds. Unix time does the same. A leap second
//     is accepted only at 23:59 UTC.
//   - A fraction can have more than 9 digits only when the extra digits are
//     zeros. They are insignificant (section 3.15), so the value does not
//     change. A non-zero digit after the 9th (finer than a nanosecond, the
//     resolution of time.Time) is rejected, so NewDateTime never rounds or
//     cuts a value.
//
// NewDateTime returns a *ValidationError that wraps:
//   - ErrEmptyValue if the input is empty.
//   - ErrInvalidValue if the input does not have the shape above, if a
//     field is out of range (for example month 13, February 30, hour 24 or
//     an offset outside -23:59 to +23:59), if a leap second is not at
//     23:59 UTC, if the fraction is finer than a nanosecond, or if the
//     value in UTC falls outside the years 0000 to 9999 (an RFC 3339 year
//     has four digits, so String could not write it).
func NewDateTime(input string) (DateTime, error) {
	if input == "" {
		return DateTime{}, emptyValue(
			"",
			dateTimeType,
			dateTimeRule,
			dateTimeSection,
		)
	}

	parts, err := splitDateTime(input)
	if err != nil {
		return DateTime{}, err
	}

	timestamp, parseErr := time.Parse(time.RFC3339Nano, parts.normalized)
	if parseErr != nil {
		return DateTime{}, invalidValue(
			"",
			dateTimeType,
			input,
			dateTimeRule+" (RFC 3339): a date or time field is out of "+
				"range",
			dateTimeSection,
		)
	}

	utc := timestamp.UTC()

	if parts.leapSecond {
		if utc.Hour() != lastHour || utc.Minute() != lastMinute {
			return DateTime{}, invalidValue(
				"",
				dateTimeType,
				input,
				"RFC 3339 leap second: second 60 is allowed only at "+
					"23:59 UTC",
				"",
			)
		}

		utc = utc.Add(time.Second)
	}

	return newDateTimeUTC(input, utc)
}

// NewDateTimeFromTime creates a DateTime from a time.Time, so an
// application does not need to format a value and parse it again. The
// value is converted to UTC (section 3.14 recommends UTC) and the monotonic
// clock reading is removed; the point in time does not change.
//
// Spec: OCPP 1.6 Edition 2, section 3.15 Time notations.
//
// NewDateTimeFromTime returns a *ValidationError that wraps ErrInvalidValue
// if the value in UTC falls outside the years 0000 to 9999 (an RFC 3339
// year has four digits, so String could not write it).
func NewDateTimeFromTime(value time.Time) (DateTime, error) {
	utc := value.Round(0).UTC()

	return newDateTimeUTC(utc.Format(time.RFC3339Nano), utc)
}

// newDateTimeUTC checks the year of a UTC value and returns the DateTime.
// input is the value that the caller gave, for the error.
func newDateTimeUTC(input string, utc time.Time) (DateTime, error) {
	if year := utc.Year(); year < minDateTimeYear || year > maxDateTimeYear {
		return DateTime{}, invalidValue(
			"",
			dateTimeType,
			input,
			fmt.Sprintf(
				"RFC 3339 has a four-digit year: the year in UTC must be "+
					"%04d to %04d (got %d)",
				minDateTimeYear,
				maxDateTimeYear,
				year,
			),
			"",
		)
	}

	return DateTime{value: utc}, nil
}

// dateTimeParts is the result of splitDateTime.
type dateTimeParts struct {
	// normalized is the input with second 60 replaced by 59 and the
	// insignificant fraction digits after the 9th removed, ready for
	// time.Parse.
	normalized string
	// leapSecond is true when the input has second 60.
	leapSecond bool
}

// splitDateTime checks the exact RFC 3339 shape of input, which time.Parse
// does not do (it accepts a one-digit hour and a comma before the
// fraction). It checks the offset range and the fraction length, and it
// prepares the input for time.Parse. time.Parse checks the range of the
// date and time fields.
func splitDateTime(input string) (dateTimeParts, error) {
	if !hasDateTimeShape(input) {
		return dateTimeParts{}, invalidValue(
			"",
			dateTimeType,
			input,
			dateTimeRule+" (RFC 3339): the shape must be "+
				"YYYY-MM-DDThh:mm:ss[.fraction] then Z or +hh:mm or -hh:mm",
			dateTimeSection,
		)
	}

	err := validateOffset(input)
	if err != nil {
		return dateTimeParts{}, err
	}

	head := input[:secondsEnd]
	rest := input[secondsEnd:]
	parts := dateTimeParts{}

	if input[secondsEnd-2:secondsEnd] == leapSecond {
		parts.leapSecond = true
		head = input[:secondsEnd-2] + lastSecond
	}

	zone := rest[strings.IndexAny(rest, "Z+-"):]
	fraction := strings.TrimSuffix(rest, zone)

	if len(fraction) > maxFractionLength {
		if strings.Trim(fraction[maxFractionLength:], "0") != "" {
			return dateTimeParts{}, invalidValue(
				"",
				dateTimeType,
				input,
				"time.Time holds nanoseconds: a fraction digit after the "+
					"9th must be 0",
				"",
			)
		}

		fraction = fraction[:maxFractionLength]
	}

	parts.normalized = head + fraction + zone

	return parts, nil
}

// hasDateTimeShape reports whether input has the RFC 3339 date-time shape
// YYYY-MM-DDThh:mm:ss[.fraction](Z|+hh:mm|-hh:mm), with every digit in
// place. It does not check the range of the fields.
func hasDateTimeShape(input string) bool {
	if len(input) < minDateTimeLength {
		return false
	}

	for index := range secondsEnd {
		want, got := dateTimeLayout[index], input[index]
		if want == 'd' && !isDigit(got) || want != 'd' && got != want {
			return false
		}
	}

	rest := input[secondsEnd:]

	if rest[0] == '.' {
		digits := 1
		for digits < len(rest) && isDigit(rest[digits]) {
			digits++
		}

		if digits == 1 {
			return false
		}

		rest = rest[digits:]
	}

	if rest == "Z" {
		return true
	}

	return len(rest) == offsetLength &&
		(rest[0] == '+' || rest[0] == '-') &&
		isDigit(rest[1]) && isDigit(rest[2]) && rest[3] == ':' &&
		isDigit(rest[4]) && isDigit(rest[5])
}

// isDigit reports whether b is an ASCII digit.
func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

// validateOffset checks the hour and minute of a numeric offset. The input
// must already have the RFC 3339 shape. time.Parse accepts offset hours up
// to 24 and offset minutes up to 99, but RFC 3339 allows 00-23 and 00-59.
func validateOffset(input string) error {
	if strings.HasSuffix(input, "Z") {
		return nil
	}

	offset := input[len(input)-offsetLength:]

	hour, hourErr := strconv.Atoi(offset[1:3])
	minute, minuteErr := strconv.Atoi(offset[4:6])

	if hourErr != nil || minuteErr != nil ||
		hour > maxOffsetHour || minute > maxOffsetMinute {
		return invalidValue(
			"",
			dateTimeType,
			input,
			"RFC 3339 time zone offset must be -23:59 to +23:59",
			"",
		)
	}

	return nil
}

// Value returns the point in time as a time.Time in UTC.
func (dt DateTime) Value() time.Time {
	return dt.value
}

// String implements fmt.Stringer. It returns the value in UTC in RFC 3339
// notation, with fractional seconds only when they are significant
// (section 3.15: senders MAY omit insignificant fractions of seconds).
func (dt DateTime) String() string {
	return dt.value.Format(time.RFC3339Nano)
}
