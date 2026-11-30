package ocpp16types

import (
	"errors"
	"testing"
)

func validProfileFields(t *testing.T) ChargingProfileFields {
	t.Helper()

	return ChargingProfileFields{
		ChargingProfileId:      mustInteger(t, sampleOne),
		TransactionId:          nil,
		StackLevel:             mustInteger(t, sampleZero),
		ChargingProfilePurpose: ChargingProfilePurposeTypeTxDefaultProfile,
		ChargingProfileKind:    ChargingProfileKindTypeRelative,
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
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
	fields.StackLevel = mustInteger(t, sampleTwo)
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
	*fields.TransactionId = mustInteger(t, sampleOne)

	wantString(
		t,
		"ChargingProfileId()",
		profile.ChargingProfileId().String(),
		"7",
	)
	wantString(t, "TransactionId()", profile.TransactionId().String(), "42")
	wantString(t, "StackLevel()", profile.StackLevel().String(), "2")
	wantString(
		t,
		"ChargingProfilePurpose()",
		profile.ChargingProfilePurpose().String(),
		"TxProfile",
	)
	wantString(
		t,
		"ChargingProfileKind()",
		profile.ChargingProfileKind().String(),
		"Recurring",
	)
	wantString(
		t,
		"RecurrencyKind()",
		profile.RecurrencyKind().String(),
		"Daily",
	)
	wantString(
		t,
		"ValidFrom()",
		profile.ValidFrom().String(),
		"2025-01-01T00:00:00Z",
	)
	wantString(
		t,
		"ValidTo()",
		profile.ValidTo().String(),
		"2025-12-31T23:59:59Z",
	)
	wantString(
		t,
		"ChargingSchedule()",
		profile.ChargingSchedule().String(),
		"ChargingSchedule{chargingRateUnit: A, chargingSchedulePeriod: [2 "+
			"items]}",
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
		Field: "transactionId",
		Type:  integerType,
		Value: "42",
		Rule: "Optional. Only valid if ChargingProfilePurpose is set to " +
			"TxProfile, the transactionId MAY be used to match the profile " +
			"to a specific transaction.",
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
		Field: "recurrencyKind",
		Type:  "RecurrencyKindType",
		Value: "Weekly",
		Rule: "SHALL only be used when the field: recurrencyKind is set " +
			"to: Recurring. [errata v4.0 item 3.56; the field meant is " +
			"chargingProfileKind]",
		Section: "7.8",
		Err:     ErrInvalidValue,
	})
}

func TestNewChargingProfile_EveryRule(t *testing.T) {
	t.Parallel()

	transactionId := mustInteger(t, 42)
	recurrency := RecurrencyKindType("Hourly")

	_, err := NewChargingProfile(ChargingProfileFields{
		ChargingProfileId:      mustInteger(t, sampleOne),
		TransactionId:          &transactionId,
		StackLevel:             mustInteger(t, -1),
		ChargingProfilePurpose: ChargingProfilePurposeTypeTxDefaultProfile,
		ChargingProfileKind:    ChargingProfileKindTypeAbsolute,
		RecurrencyKind:         &recurrency,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule:       ChargingSchedule{},
	})

	assertFields(t, err, []string{
		"stackLevel",
		"recurrencyKind",
		"chargingSchedule.chargingRateUnit",
		"chargingSchedule.chargingSchedulePeriod",
		"transactionId",
		"recurrencyKind",
	})

	for _, index := range []int{2, 3} {
		if !errors.Is(ValidationErrors(err)[index], ErrEmptyValue) {
			t.Errorf(
				"chargingSchedule error = %v, want ErrEmptyValue",
				ValidationErrors(err)[index],
			)
		}
	}
}

// TestNewChargingProfile_LinkedRulesNeedAValue checks that a rule that links
// two fields does not run when the field it depends on is empty or unknown,
// and that an empty RecurrencyKind gets one error only.
func TestNewChargingProfile_LinkedRulesNeedAValue(t *testing.T) {
	t.Parallel()

	transactionId := mustInteger(t, 42)
	recurrency := RecurrencyKindTypeDaily
	emptyRecurrency := RecurrencyKindType("")

	tests := []struct {
		name   string
		fields func(*ChargingProfileFields)
		want   []string
	}{
		{
			name: "empty recurrencyKind on an Absolute profile",
			fields: func(fields *ChargingProfileFields) {
				fields.ChargingProfileKind = ChargingProfileKindTypeAbsolute
				fields.RecurrencyKind = &emptyRecurrency
			},
			want: []string{"recurrencyKind"},
		},
		{
			name: "empty purpose with transactionId",
			fields: func(fields *ChargingProfileFields) {
				fields.ChargingProfilePurpose = ""
				fields.TransactionId = &transactionId
			},
			want: []string{"chargingProfilePurpose"},
		},
		{
			name: "unknown purpose with transactionId",
			fields: func(fields *ChargingProfileFields) {
				fields.ChargingProfilePurpose = "Bogus"
				fields.TransactionId = &transactionId
			},
			want: []string{"chargingProfilePurpose"},
		},
		{
			name: "empty kind with recurrencyKind",
			fields: func(fields *ChargingProfileFields) {
				fields.ChargingProfileKind = ""
				fields.RecurrencyKind = &recurrency
			},
			want: []string{"chargingProfileKind"},
		},
		{
			name: "unknown kind with recurrencyKind",
			fields: func(fields *ChargingProfileFields) {
				fields.ChargingProfileKind = "Bogus"
				fields.RecurrencyKind = &recurrency
			},
			want: []string{"chargingProfileKind"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := validProfileFields(t)
			test.fields(&fields)

			_, err := NewChargingProfile(fields)

			assertFields(t, err, test.want)
		})
	}

	fields := validProfileFields(t)
	fields.ChargingProfileKind = ChargingProfileKindTypeAbsolute
	fields.RecurrencyKind = &emptyRecurrency

	_, err := NewChargingProfile(fields)
	if !errors.Is(err, ErrEmptyValue) || errors.Is(err, ErrInvalidValue) {
		t.Errorf(
			"empty recurrencyKind: error = %v, want ErrEmptyValue only",
			err,
		)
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
