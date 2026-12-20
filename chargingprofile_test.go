//go:build !functional && !integration

package ocpp16types

import (
	"errors"
	"testing"
)

const (
	// sampleProfileId is the chargingProfileId of a full profile.
	sampleProfileId = 7
	// fieldRecurrencyKind is the spec name of the field recurrencyKind.
	fieldRecurrencyKind = "recurrencyKind"
	// unitErrorIndex and periodErrorIndex are the indexes of the
	// chargingSchedule errors among the errors of a profile that breaks
	// every rule.
	unitErrorIndex   = 2
	periodErrorIndex = 3
)

// profileFieldTest changes valid profile fields and lists the fields that
// NewChargingProfile must report.
type profileFieldTest struct {
	name   string
	fields func(*ChargingProfileFields)
	want   []string
}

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

	transactionId := mustInteger(t, sampleTransactionId)
	recurrency := RecurrencyKindTypeDaily
	validFrom := mustDateTime(t, "2025-01-01T00:00:00Z")
	validTo := mustDateTime(t, "2025-12-31T23:59:59Z")

	fields := validProfileFields(t)
	fields.ChargingProfileId = mustInteger(t, sampleProfileId)
	fields.TransactionId = &transactionId
	fields.StackLevel = mustInteger(t, sampleTwo)
	fields.ChargingProfilePurpose = ChargingProfilePurposeTypeTxProfile
	fields.ChargingProfileKind = ChargingProfileKindTypeRecurring
	fields.RecurrencyKind = &recurrency
	fields.ValidFrom = &validFrom
	fields.ValidTo = &validTo

	profile, err := NewChargingProfile(fields)
	if err != nil {
		t.Fatalf("NewChargingProfile() error = %v", err)
	}

	// The profile keeps its own copies of the caller's values.
	*fields.TransactionId = mustInteger(t, sampleOne)

	checkFullProfile(t, profile)
}

// checkFullProfile checks every getter of the profile that
// TestNewChargingProfile_AllFields builds.
func checkFullProfile(t *testing.T, profile ChargingProfile) {
	t.Helper()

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
	fields.StackLevel = mustInteger(t, sampleNegative)

	_, err := NewChargingProfile(fields)

	requireValidationError(t, err, ValidationError{
		Field:   "stackLevel",
		Type:    integerType,
		Value:   "-1",
		Rule:    "integer >=0",
		Section: chargingProfileSection,
		Err:     ErrInvalidValue,
	})
}

func TestNewChargingProfile_TransactionIdOnlyWithTxProfile(t *testing.T) {
	t.Parallel()

	transactionId := mustInteger(t, sampleTransactionId)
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
		Section: chargingProfileSection,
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
		Field: fieldRecurrencyKind,
		Type:  "RecurrencyKindType",
		Value: "Weekly",
		Rule: "SHALL only be used when the field: recurrencyKind is set " +
			"to: Recurring. [errata v4.0 item 3.56; the field meant is " +
			"chargingProfileKind]",
		Section: chargingProfileSection,
		Err:     ErrInvalidValue,
	})
}

func TestNewChargingProfile_EveryRule(t *testing.T) {
	t.Parallel()

	transactionId := mustInteger(t, sampleTransactionId)
	recurrency := RecurrencyKindType("Hourly")

	_, err := NewChargingProfile(ChargingProfileFields{
		ChargingProfileId:      mustInteger(t, sampleOne),
		TransactionId:          &transactionId,
		StackLevel:             mustInteger(t, sampleNegative),
		ChargingProfilePurpose: ChargingProfilePurposeTypeTxDefaultProfile,
		ChargingProfileKind:    ChargingProfileKindTypeAbsolute,
		RecurrencyKind:         &recurrency,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule:       ChargingSchedule{},
	})

	assertFields(t, err, []string{
		"stackLevel",
		fieldRecurrencyKind,
		"chargingSchedule.chargingRateUnit",
		"chargingSchedule.chargingSchedulePeriod",
		"transactionId",
		fieldRecurrencyKind,
	})

	for _, index := range []int{unitErrorIndex, periodErrorIndex} {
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

	transactionId := mustInteger(t, sampleTransactionId)
	recurrency := RecurrencyKindTypeDaily
	emptyRecurrency := RecurrencyKindType("")

	runProfileFieldTests(t, []profileFieldTest{
		{
			name: "empty recurrencyKind on an Absolute profile",
			fields: func(fields *ChargingProfileFields) {
				fields.ChargingProfileKind = ChargingProfileKindTypeAbsolute
				fields.RecurrencyKind = &emptyRecurrency
			},
			want: []string{fieldRecurrencyKind},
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
				fields.ChargingProfilePurpose = testUnknownValue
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
				fields.ChargingProfileKind = testUnknownValue
				fields.RecurrencyKind = &recurrency
			},
			want: []string{"chargingProfileKind"},
		},
	})
}

// runProfileFieldTests runs each test as a parallel subtest.
func runProfileFieldTests(t *testing.T, tests []profileFieldTest) {
	t.Helper()

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := validProfileFields(t)
			test.fields(&fields)

			_, err := NewChargingProfile(fields)

			assertFields(t, err, test.want)
		})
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
