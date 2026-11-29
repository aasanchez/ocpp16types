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
	// dateTimeProfile starts the rule of every check of the RFC 3339
	// profile. Section 3.15 asks for ISO 8601; the package checks the RFC
	// 3339 profile of ISO 8601, which the official OCPP 1.6 JSON schemas
	// use (format "date-time"). This is a package policy, so the rule names
	// the profile and the section it implements.
	dateTimeProfile = "RFC 3339 date-time, the ISO 8601 profile of the " +
		"OCPP 1.6 JSON schemas"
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
	// dateSeparatorIndex is the index of the letter T between the date and
	// the time.
	dateSeparatorIndex = 10
	// minDateTimeLength is the shortest RFC 3339 date-time, with "Z".
	minDateTimeLength = secondsEnd + 1
	// maxFractionLength is the number of fraction digits that time.Time
	// holds (nanoseconds).
	maxFractionLength = 1 + 9
	// leapSecond is second 60, which ISO 8601 and RFC 3339 allow for a
	// leap second. time.Time cannot hold it.
	leapSecond = "60"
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
// Two DateTime values are equal with == when they hold the same point in time,
// because DateTime stores every value in UTC. For example,
// "2024-01-15T15:30:00+05:00" and "2024-01-15T10:30:00Z" are ==.
//
// Spec: OCPP 1.6 Edition 2, section 3.14 Time zones and section 3.15 Time
// notations. Chapter 7 uses dateTime for fields such as expiryDate (7.27),
// validFrom and validTo (7.8), startSchedule (7.13) and timestamp (7.33).
type DateTime struct {
	value time.Time
}

// NewDateTime creates a [DateTime] from an RFC 3339 string, the ISO 8601
// profile that OCPP 1.6 implementations use (section 3.15). The official
// OCPP 1.6 JSON schemas use the same profile for every dateTime field
// (format "date-time"). Section 3.15 says receivers "must be able to handle
// fractional seconds and time zone offsets", so NewDateTime accepts both.
//
// value must have exactly this shape:
//
//	YYYY-MM-DDThh:mm:ss[.fraction](Z|+hh:mm|-hh:mm)
//
// Every field has its full number of digits ("T1:30:00" is rejected), and
// the fraction uses a dot and has at least one digit. The letters T and Z
// can also be lower case, as RFC 3339 section 5.6 allows; String always
// writes them in upper case. Examples: "2024-01-15T10:30:00Z",
// "2024-01-15T10:30:00.123Z", "2024-01-15T15:30:00+05:00" and
// "2024-01-15t10:30:00z".
//
// NewDateTime stores one canonical form of the same point in time:
//   - The value is converted to UTC.
//   - A fraction can have more than 9 digits only when the extra digits are
//     zeros. They are insignificant (section 3.15), so the value does not
//     change. A non-zero digit after the 9th (finer than a nanosecond, the
//     resolution of [time.Time]) is rejected, so NewDateTime never rounds or
//     cuts a value.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if value is empty.
//   - [ErrInvalidValue] if value does not have the shape above, if a
//     field is out of range (for example month 13, February 30, hour 24 or
//     an offset outside -23:59 to +23:59), if the fraction is finer than a
//     nanosecond, or if the value in UTC falls outside the years 0000 to
//     9999 (an RFC 3339 year has four digits, so String could not write
//     it).
//   - ErrInvalidValue for a leap second (second 60, as in
//     "2016-12-31T23:59:60Z"). ISO 8601 and RFC 3339 allow it, but
//     time.Time cannot hold it. This is a package limit, not a spec rule:
//     the error has no spec section.
//
// Section 3.15 asks for ISO 8601 but names no profile of it. Checking the
// RFC 3339 profile is a package policy, taken from the official OCPP 1.6
// JSON schemas. So the Rule of a shape, range, offset or year error starts
// "RFC 3339 date-time, the ISO 8601 profile of the OCPP 1.6 JSON schemas"
// and its Section is 3.15, the section that the profile implements. A
// fraction finer than a nanosecond is also a package limit with no spec
// section.
func NewDateTime(value string) (DateTime, error) {
	if value == "" {
		return DateTime{}, emptyValue(
			"",
			dateTimeType,
			dateTimeRule,
			dateTimeSection,
		)
	}

	parts, err := splitDateTime(value)
	if err != nil {
		return DateTime{}, err
	}

	timestamp, parseErr := time.Parse(time.RFC3339Nano, parts.normalized)
	if parseErr != nil {
		return DateTime{}, invalidValue(
			"",
			dateTimeType,
			value,
			dateTimeProfile+": a date or time field is out of range",
			dateTimeSection,
		)
	}

	return newDateTimeUTC(value, timestamp.UTC())
}

// newDateTimeUTC checks the year of a UTC value and returns the [DateTime].
// input is the value that the caller gave, for the error.
func newDateTimeUTC(input string, utc time.Time) (DateTime, error) {
	if year := utc.Year(); year < minDateTimeYear || year > maxDateTimeYear {
		return DateTime{}, invalidValue(
			"",
			dateTimeType,
			input,
			fmt.Sprintf(
				"%s: the year has four digits, so the year in UTC must be "+
					"%04d to %04d (got %d)",
				dateTimeProfile,
				minDateTimeYear,
				maxDateTimeYear,
				year,
			),
			dateTimeSection,
		)
	}

	return DateTime{value: utc}, nil
}

// dateTimeParts is the result of splitDateTime.
type dateTimeParts struct {
	// normalized is the input with the insignificant fraction digits after
	// the 9th removed, ready for time.Parse.
	normalized string
}

// splitDateTime checks the exact RFC 3339 shape of input, which [time.Parse]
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
			dateTimeProfile+": the shape must be "+
				"YYYY-MM-DDThh:mm:ss[.fraction] then Z or +hh:mm or -hh:mm",
			dateTimeSection,
		)
	}

	err := validateOffset(input)
	if err != nil {
		return dateTimeParts{}, err
	}

	if input[secondsEnd-len(leapSecond):secondsEnd] == leapSecond {
		return dateTimeParts{}, invalidValue(
			"",
			dateTimeType,
			input,
			"package limit: time.Time cannot hold a leap second "+
				"(second 60)",
			"",
		)
	}

	// RFC 3339 section 5.6 allows a lower case "t" and "z". time.Parse
	// needs the upper case letters, and String writes them.
	head := input[:dateSeparatorIndex] + "T" +
		input[dateSeparatorIndex+1:secondsEnd]
	rest := input[secondsEnd:]
	parts := dateTimeParts{}

	zone := rest[strings.IndexAny(rest, "Zz+-"):]
	fraction := strings.TrimSuffix(rest, zone)

	if zone == "z" {
		zone = "Z"
	}

	if len(fraction) > maxFractionLength {
		if strings.Trim(fraction[maxFractionLength:], "0") != "" {
			return dateTimeParts{}, invalidValue(
				"",
				dateTimeType,
				input,
				"package limit: time.Time holds nanoseconds, so a "+
					"fraction digit after the 9th must be 0",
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
		if index == dateSeparatorIndex && got == 't' {
			continue
		}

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

	if rest == "Z" || rest == "z" {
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
// must already have the RFC 3339 shape. [time.Parse] accepts offset hours up
// to 24 and offset minutes up to 99, but RFC 3339 allows 00-23 and 00-59.
func validateOffset(input string) error {
	if strings.HasSuffix(input, "Z") || strings.HasSuffix(input, "z") {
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
			dateTimeProfile+": the time zone offset must be -23:59 to "+
				"+23:59",
			dateTimeSection,
		)
	}

	return nil
}

// Value returns the point in time as a [time.Time] in UTC.
func (d DateTime) Value() time.Time {
	return d.value
}

// String implements [fmt.Stringer]. It returns the value in UTC in RFC 3339
// notation, with fractional seconds only when they are significant
// (section 3.15: senders MAY omit insignificant fractions of seconds).
func (d DateTime) String() string {
	return d.value.Format(time.RFC3339Nano)
}
