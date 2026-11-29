package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = RecurrencyKindType("")

// RecurrencyKindType is the "Type of recurrence of a charging profile, as
// used in ChargingProfile" (OCPP 1.6 section 7.37).
//
// A ChargingProfile accepts recurrencyKind only when chargingProfileKind is
// Recurring (section 7.8, errata 3.56).
type RecurrencyKindType string

// RecurrencyKindType enumeration values as defined in OCPP 1.6.
const (
	// RecurrencyKindDaily indicates the schedule repeats every 24 hours.
	RecurrencyKindDaily RecurrencyKindType = "Daily"
	// RecurrencyKindWeekly indicates the schedule repeats every 7 days
	// starting from startSchedule.
	RecurrencyKindWeekly RecurrencyKindType = "Weekly"
)

// IsValid checks if the RecurrencyKindType value is valid per OCPP 1.6.
func (r RecurrencyKindType) IsValid() bool {
	switch r {
	case RecurrencyKindDaily,
		RecurrencyKindWeekly:
		return true
	default:
		return false
	}
}

// String returns the string representation of RecurrencyKindType.
func (r RecurrencyKindType) String() string {
	return string(r)
}
