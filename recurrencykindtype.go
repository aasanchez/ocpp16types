package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = RecurrencyKindType("")

// RecurrencyKindType is the OCPP 1.6 enumeration RecurrencyKindType: "Type of
// recurrence of a charging profile, as used in ChargingProfile."
//
// A [ChargingProfile] accepts recurrencyKind only when chargingProfileKind is
// Recurring (section 7.8, errata v4.0 item 3.56). [NewChargingProfile] checks
// that rule.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.37 RecurrencyKindType.
type RecurrencyKindType string

// [RecurrencyKindType] values, as defined in OCPP 1.6 Edition 2, section 7.37.
const (
	// RecurrencyKindTypeDaily is "Daily": "The schedule restarts every 24
	// hours, at the same time as in the startSchedule."
	RecurrencyKindTypeDaily RecurrencyKindType = "Daily"
	// RecurrencyKindTypeWeekly is "Weekly": "The schedule restarts every 7
	// days, at the same time and day-of-the-week as in the
	// startSchedule."
	RecurrencyKindTypeWeekly RecurrencyKindType = "Weekly"
)

// IsValid reports whether the value is one of the [RecurrencyKindType] values
// in OCPP 1.6 Edition 2, section 7.37.
func (r RecurrencyKindType) IsValid() bool {
	switch r {
	case RecurrencyKindTypeDaily,
		RecurrencyKindTypeWeekly:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (r RecurrencyKindType) String() string {
	return string(r)
}

// ParseRecurrencyKindType returns the [RecurrencyKindType] whose value is
// exactly input, as spelled in OCPP 1.6 Edition 2, section 7.37. The match is
// case-sensitive and input is not trimmed. For example,
// ParseRecurrencyKindType("Daily") returns RecurrencyKindTypeDaily, but
// ParseRecurrencyKindType("daily") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     RecurrencyKindType values of section 7.37.
func ParseRecurrencyKindType(input string) (RecurrencyKindType, error) {
	return parseEnum[RecurrencyKindType](input, "RecurrencyKindType", "7.37")
}
