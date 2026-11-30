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
	dateTimeRule    = "Implementations MUST use ISO 8601 date time notation."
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
	// offsetLayout is an RFC 3339 numeric offset after its sign, where d is
	// a digit. offsetLength is the length of the offset with its sign.
	offsetLayout = "dd:dd"
	offsetLength = len(plusSign) + len(offsetLayout)
	// offsetHourStart, offsetHourEnd, offsetMinuteStart and offsetMinuteEnd
	// bound the hour and the minute in "+hh:mm".
	offsetHourStart   = 1
	offsetHourEnd     = 3
	offsetMinuteStart = 4
	offsetMinuteEnd   = 6
	// utcDesignator is the zone of a UTC date-time. RFC 3339 section 5.6
	// also allows the lower case "z".
	utcDesignator      = "Z"
	utcDesignatorLower = "z"
	// plusSign and minusSign start a numeric offset.
	plusSign  = "+"
	minusSign = "-"
	// fractionSeparator starts the fraction of a second.
	fractionSeparator = '.'
	// maxOffsetHour and maxOffsetMinute are the largest offset parts that
	// RFC 3339 allows (time-numoffset uses time-hour and time-minute).
	maxOffsetHour   = 23
	maxOffsetMinute = 59
	// dateTimeLayout is the fixed start of an RFC 3339 date-time, where d
	// is a digit. secondsEnd is its length.
	dateTimeLayout = "dddd-dd-ddTdd:dd:dd"
	secondsEnd     = len(dateTimeLayout)
	// dateSeparatorIndex is the index of the letter T between the date and
	// the time. timeStart is the index of the hour.
	dateSeparatorIndex = 10
	timeStart          = dateSeparatorIndex + 1
	// minDateTimeLength is the shortest RFC 3339 date-time, with "Z".
	minDateTimeLength = secondsEnd + 1
	// maxFractionLength is the number of fraction digits that time.Time
	// holds (nanoseconds).
	maxFractionLength = 1 + 9
	// leapSecond is second 60, which ISO 8601 and RFC 3339 allow for a
	// leap second. time.Time cannot hold it.
	leapSecond = "60"
	// lastSecond replaces a leap second for the range check of time.Parse,
	// which rejects second 60.
	lastSecond = "59"
	// leapSecondHour and leapSecondMinute are the UTC hour and minute of a
	// leap second: 23:59:60 UTC (RFC 3339 section 5.7).
	leapSecondHour   = 23
	leapSecondMinute = 59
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
// The zero value DateTime{} is a valid value: 0001-01-01T00:00:00Z, the
// zero value of [time.Time]. A required dateTime field that is not set
// therefore holds that point in time and passes validation.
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
// To build a DateTime from a [time.Time], such as time.Now(), format it in
// UTC first:
//
//	dateTime, err := ocpp16types.NewDateTime(t.UTC().Format(time.RFC3339Nano))
//
// Call UTC before Format. RFC3339Nano writes the offset in hours and
// minutes only, so an offset with seconds (some historical local times)
// would be cut, and the point in time would move. The error is not nil
// only when t is outside the years 0000 to 9999 in UTC.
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
//     an offset outside -23:59 to +23:59), or if the fraction is finer
//     than a nanosecond.
//   - ErrInvalidValue if the value in UTC falls outside the years 0000 to
//     9999, as "0000-01-01T00:00:00+01:00" (year -1 in UTC) and
//     "9999-12-31T23:59:59-01:00" (year 10000 in UTC) do. RFC 3339 allows
//     both, but DateTime stores the value in UTC and String writes a year
//     of four digits. This is a package limit: the error has no spec
//     section.
//   - ErrInvalidValue for a leap second (second 60 at 23:59 UTC, as in
//     "2016-12-31T23:59:60Z"). ISO 8601 and RFC 3339 allow it, but
//     time.Time cannot hold it. This is a package limit, not a spec rule:
//     the error has no spec section. Second 60 at any other time in UTC,
//     such as "2016-12-31T10:30:60Z", is out of range (RFC 3339 section
//     5.7).
//
// NewDateTime checks the shape, the offset and the range of every field
// before the two package limits (a leap second and a fraction finer than a
// nanosecond). So a value with a field out of range, such as
// "2024-02-30T23:59:60Z", always gets the range error.
//
// Section 3.15 asks for ISO 8601 but names no profile of it. Checking the
// RFC 3339 profile is a package policy, taken from the official OCPP 1.6
// JSON schemas. So the Rule of a shape, range, offset or year error starts
// "RFC 3339 date-time, the ISO 8601 profile of the OCPP 1.6 JSON schemas"
// and its Section is 3.15, the section that the profile implements. A
// fraction finer than a nanosecond and a year outside 0000 to 9999 in UTC
// are also package limits with no spec section.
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

	// time.Parse checks the range of every field first, so that a value
	// with a field out of range, such as "2024-02-30T23:59:60Z", gets the
	// range error, not a package limit. time.Parse rejects second 60, so
	// the check reads a leap second as second 59.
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

	err = checkPackageLimits(value, parts, timestamp.UTC())
	if err != nil {
		return DateTime{}, err
	}

	return newDateTimeUTC(value, timestamp.UTC())
}

// checkPackageLimits checks the two values that RFC 3339 allows but that
// [time.Time] cannot hold: a leap second and a fraction finer than a
// nanosecond. It runs after the range check, so it sees only values whose
// fields are in range. utc is the value in UTC, with a leap second read as
// second 59.
func checkPackageLimits(
	input string,
	parts dateTimeParts,
	utc time.Time,
) error {
	if parts.leapSecond {
		// RFC 3339 section 5.7 allows second 60 only for a leap second,
		// which happens at 23:59:60 UTC.
		if utc.Hour() != leapSecondHour || utc.Minute() != leapSecondMinute {
			return invalidValue(
				"",
				dateTimeType,
				input,
				dateTimeProfile+": second 60 is a leap second, which "+
					"happens only at 23:59:60 UTC",
				dateTimeSection,
			)
		}

		return invalidValue(
			"",
			dateTimeType,
			input,
			"package limit: time.Time cannot hold a leap second "+
				"(second 60)",
			"",
		)
	}

	if parts.fractionTooFine {
		return invalidValue(
			"",
			dateTimeType,
			input,
			"package limit: time.Time holds nanoseconds, so a "+
				"fraction digit after the 9th must be 0",
			"",
		)
	}

	return nil
}

// newDateTimeUTC checks the year of a UTC value and returns the [DateTime].
// input is the value that the caller gave, for the error. The year check is
// a package limit, not a rule of RFC 3339: "0000-01-01T00:00:00+01:00" is a
// valid RFC 3339 value, but its year in UTC is -1, which String cannot
// write.
func newDateTimeUTC(input string, utc time.Time) (DateTime, error) {
	if year := utc.Year(); year < minDateTimeYear || year > maxDateTimeYear {
		return DateTime{}, invalidValue(
			"",
			dateTimeType,
			input,
			fmt.Sprintf(
				"package limit: DateTime stores the value in UTC, and "+
					"String writes an RFC 3339 year of four digits, so "+
					"the year in UTC must be %04d to %04d",
				minDateTimeYear,
				maxDateTimeYear,
			),
			"",
		)
	}

	return DateTime{value: utc}, nil
}

// dateTimeParts is the result of splitDateTime.
type dateTimeParts struct {
	// normalized is the input ready for time.Parse: the fraction is cut to
	// 9 digits, and a leap second is written as second 59.
	normalized string
	// leapSecond reports whether the input has second 60.
	leapSecond bool
	// fractionTooFine reports whether the fraction has a non-zero digit
	// after the 9th.
	fractionTooFine bool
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

	var parts dateTimeParts

	// RFC 3339 section 5.6 allows a lower case "t" and "z". time.Parse
	// needs the upper case letters, and String writes them.
	head := input[:dateSeparatorIndex] + "T" +
		input[timeStart:secondsEnd]
	rest := input[secondsEnd:]

	if head[secondsEnd-len(leapSecond):] == leapSecond {
		parts.leapSecond = true
		head = head[:secondsEnd-len(leapSecond)] + lastSecond
	}

	zone := rest[strings.IndexAny(rest, "Zz+-"):]
	fraction := strings.TrimSuffix(rest, zone)

	if zone == utcDesignatorLower {
		zone = utcDesignator
	}

	if len(fraction) > maxFractionLength {
		parts.fractionTooFine =
			strings.Trim(fraction[maxFractionLength:], "0") != ""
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

	// RFC 3339 section 5.6 allows a lower case "t".
	head := []byte(input[:secondsEnd])
	if head[dateSeparatorIndex] == 't' {
		head[dateSeparatorIndex] = 'T'
	}

	if !matchesLayout(string(head), dateTimeLayout) {
		return false
	}

	zone, ok := skipFraction(input[secondsEnd:])
	if !ok {
		return false
	}

	return isZone(zone)
}

// matchesLayout reports whether text has the length of layout and matches
// it byte by byte, where d in layout stands for an ASCII digit.
func matchesLayout(text, layout string) bool {
	if len(text) != len(layout) {
		return false
	}

	for index := range len(layout) {
		want, got := layout[index], text[index]
		if want == 'd' && !isDigit(got) || want != 'd' && got != want {
			return false
		}
	}

	return true
}

// skipFraction returns rest without its leading fraction of a second, a
// period and one or more digits. It reports false when rest has a period
// with no digit after it.
func skipFraction(rest string) (string, bool) {
	if !strings.HasPrefix(rest, string(fractionSeparator)) {
		return rest, true
	}

	fraction := rest[len("."):]
	remainder := strings.TrimLeft(fraction, "0123456789")

	return remainder, len(remainder) < len(fraction)
}

// isZone reports whether zone is "Z", "z" or a numeric offset with the
// shape +hh:mm or -hh:mm.
func isZone(zone string) bool {
	if zone == utcDesignator || zone == utcDesignatorLower {
		return true
	}

	if zone == "" {
		return false
	}

	sign, offset := zone[:len(plusSign)], zone[len(plusSign):]

	return (sign == plusSign || sign == minusSign) &&
		matchesLayout(offset, offsetLayout)
}

// isDigit reports whether b is an ASCII digit.
func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

// validateOffset checks the hour and minute of a numeric offset. The input
// must already have the RFC 3339 shape. [time.Parse] accepts offset hours up
// to 24 and offset minutes up to 99, but RFC 3339 allows 00-23 and 00-59.
func validateOffset(input string) error {
	if strings.HasSuffix(input, utcDesignator) ||
		strings.HasSuffix(input, utcDesignatorLower) {
		return nil
	}

	offset := input[len(input)-offsetLength:]

	hour, hourErr := strconv.Atoi(offset[offsetHourStart:offsetHourEnd])
	minute, minuteErr := strconv.Atoi(
		offset[offsetMinuteStart:offsetMinuteEnd],
	)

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
