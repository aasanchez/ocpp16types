package ocpp16types

import (
	"errors"
	"testing"
)

func validProfileFields(t *testing.T) ChargingProfileFields {
	t.Helper()

	return ChargingProfileFields{
		ChargingProfileId:      mustInteger(t, 1),
		StackLevel:             mustInteger(t, 0),
		ChargingProfilePurpose: ChargingProfilePurposeTypeTxDefaultProfile,
		ChargingProfileKind:    ChargingProfileKindTypeRelative,
		ChargingSchedule:       mustSchedule(t),
	}
}

func TestNewChargingProfile_AllFields(t *testing.T) {
	t.Parallel()

	transactionId := mustInteger(t, 42)
	recurrency := RecurrencyKindTypeDaily
	from := mustDateTime(t, "2025-01-01T00:00:00Z")
	to := mustDateTime(t, "2025-12-31T23:59:59Z")

	fields := validProfileFields(t)
	fields.ChargingProfileId = mustInteger(t, 7)
	fields.TransactionId = &transactionId
	fields.StackLevel = mustInteger(t, 2)
	fields.ChargingProfilePurpose = ChargingProfilePurposeTypeTxProfile
	fields.ChargingProfileKind = ChargingProfileKindTypeRecurring
	fields.RecurrencyKind = &recurrency
	fields.ValidFrom = &from
	fields.ValidTo = &to

	profile, err := NewChargingProfile(fields)
	if err != nil {
		t.Fatalf("NewChargingProfile() error = %v", err)
	}

	// The profile keeps its own copies of the caller's values.
	*fields.TransactionId = mustInteger(t, 1)

	wantString(t, "ChargingProfileId()", profile.ChargingProfileId().String(), "7")
	wantString(t, "TransactionId()", profile.TransactionId().String(), "42")
	wantString(t, "StackLevel()", profile.StackLevel().String(), "2")
	wantString(t, "ChargingProfilePurpose()", profile.ChargingProfilePurpose().String(), "TxProfile")
	wantString(t, "ChargingProfileKind()", profile.ChargingProfileKind().String(), "Recurring")
	wantString(t, "RecurrencyKind()", profile.RecurrencyKind().String(), "Daily")
	wantString(t, "ValidFrom()", profile.ValidFrom().String(), "2025-01-01T00:00:00Z")
	wantString(t, "ValidTo()", profile.ValidTo().String(), "2025-12-31T23:59:59Z")
	wantString(
		t,
		"ChargingSchedule()",
		profile.ChargingSchedule().String(),
		"ChargingSchedule{chargingRateUnit: A, chargingSchedulePeriod: [2 items]}",
	)
	wantString(
		t,
		"String()",
		profile.String(),
		"ChargingProfile{chargingProfileId: 7, transactionId: 42, "+
			"stackLevel: 2, chargingProfilePurpose: TxProfile, "+
			"chargingProfileKind: Recurring, recurrencyKind: Daily, "+
			"validFrom: 2025-01-01T00:00:00Z, validTo: 2025-12-31T23:59:59Z, "+
			"chargingSchedule: ChargingSchedule{chargingRateUnit: A, "+
			"chargingSchedulePeriod: [2 items]}}",
	)
}

func TestNewChargingProfile_Minimal(t *testing.T) {
	t.Parallel()

	profile, err := NewChargingProfile(validProfileFields(t))
	if err != nil {
		t.Fatalf("NewChargingProfile() error = %v", err)
	}

	if profile.TransactionId() != nil || profile.RecurrencyKind() != nil ||
		profile.ValidFrom() != nil || profile.ValidTo() != nil {
		t.Errorf("NewChargingProfile() = %v, want no optional fields", profile)
	}
}

func TestNewChargingProfile_RecurringWithoutRecurrencyKind(t *testing.T) {
	t.Parallel()

	fields := validProfileFields(t)
	fields.ChargingProfileKind = ChargingProfileKindTypeRecurring

	_, err := NewChargingProfile(fields)
	if err != nil {
		t.Errorf("NewChargingProfile() error = %v, want nil", err)
	}
}

func TestNewChargingProfile_NegativeStackLevel(t *testing.T) {
	t.Parallel()

	fields := validProfileFields(t)
	fields.StackLevel = mustInteger(t, -1)

	_, err := NewChargingProfile(fields)

	requireValidationError(t, err, ValidationError{
		Field:   "stackLevel",
		Type:    integerType,
		Value:   "-1",
		Rule:    "integer >=0",
		Section: "7.8",
		Err:     ErrInvalidValue,
	})
}

func TestNewChargingProfile_TransactionIdOnlyWithTxProfile(t *testing.T) {
	t.Parallel()

	transactionId := mustInteger(t, 42)
	fields := validProfileFields(t)
	fields.TransactionId = &transactionId

	_, err := NewChargingProfile(fields)

	requireValidationError(t, err, ValidationError{
		Field:   "transactionId",
		Type:    integerType,
		Value:   "42",
		Rule:    "Only valid if ChargingProfilePurpose is set to TxProfile",
		Section: "7.8",
		Err:     ErrInvalidValue,
	})
}

func TestNewChargingProfile_RecurrencyKindOnlyWithRecurring(t *testing.T) {
	t.Parallel()

	recurrency := RecurrencyKindTypeWeekly
	fields := validProfileFields(t)
	fields.RecurrencyKind = &recurrency

	_, err := NewChargingProfile(fields)

	requireValidationError(t, err, ValidationError{
		Field:   "recurrencyKind",
		Type:    "RecurrencyKindType",
		Value:   "Weekly",
		Rule:    "SHALL only be used when the field: recurrencyKind is set to: Recurring. [errata v4.0 item 3.56; the field meant is chargingProfileKind]",
		Section: "7.8",
		Err:     ErrInvalidValue,
	})
}

func TestNewChargingProfile_EveryRule(t *testing.T) {
	t.Parallel()

	transactionId := mustInteger(t, 42)
	recurrency := RecurrencyKindType("Hourly")

	_, err := NewChargingProfile(ChargingProfileFields{
		ChargingProfileId:      mustInteger(t, 1),
		TransactionId:          &transactionId,
		StackLevel:             mustInteger(t, -1),
		ChargingProfilePurpose: "Bogus",
		ChargingProfileKind:    "Bogus",
		RecurrencyKind:         &recurrency,
		ChargingSchedule:       ChargingSchedule{},
	})

	assertFields(t, err, []string{
		"stackLevel",
		"chargingProfilePurpose",
		"chargingProfileKind",
		"recurrencyKind",
		"chargingSchedule.chargingRateUnit",
		"chargingSchedule.chargingSchedulePeriod",
		"transactionId",
		"recurrencyKind",
	})

	for _, index := range []int{4, 5} {
		if !errors.Is(ValidationErrors(err)[index], ErrEmptyValue) {
			t.Errorf("chargingSchedule error = %v, want ErrEmptyValue", ValidationErrors(err)[index])
		}
	}
}

func TestChargingProfile_ZeroValueGetters(t *testing.T) {
	t.Parallel()

	var profile ChargingProfile

	if profile.TransactionId() != nil || profile.RecurrencyKind() != nil ||
		profile.ValidFrom() != nil || profile.ValidTo() != nil {
		t.Errorf("zero ChargingProfile has optional fields: %v", profile)
	}
}
