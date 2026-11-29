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
// profile that OCPP 1.6 implementations use (section 3.15). Section 3.15
// says receivers "must be able to handle fractional seconds and time zone
// offsets", so NewDateTime accepts both.
//
// The input can have fractional seconds and any time zone offset, for
// example "2024-01-15T10:30:00Z", "2024-01-15T10:30:00.123Z" or
// "2024-01-15T15:30:00+05:00". NewDateTime converts the value to UTC.
//
// NewDateTime returns a *ValidationError that wraps:
//   - ErrEmptyValue if the input is empty.
//   - ErrInvalidValue if the input is not RFC 3339 (this includes an offset
//     hour above 23 or an offset minute above 59), or if the value in UTC
//     falls outside the years 0000 to 9999 (an RFC 3339 year has four
//     digits, so String could not write it).
func NewDateTime(input string) (DateTime, error) {
	if input == "" {
		return DateTime{}, emptyValue(
			"",
			dateTimeType,
			dateTimeRule,
			dateTimeSection,
		)
	}

	timestamp, err := time.Parse(time.RFC3339, input)
	if err != nil {
		return DateTime{}, invalidValue(
			"",
			dateTimeType,
			input,
			dateTimeRule+" (RFC 3339)",
			dateTimeSection,
		)
	}

	err = validateOffset(input)
	if err != nil {
		return DateTime{}, err
	}

	utc := timestamp.UTC()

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

// validateOffset checks the hour and minute of a numeric offset. The input
// must already parse as RFC 3339. time.Parse accepts offset hours up to 24
// and offset minutes up to 99, but RFC 3339 allows 00-23 and 00-59.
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
			"RFC 3339 time zone offset "+offset+
				" is outside -23:59 to +23:59",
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
