package ocpp16types

import (
	"errors"
	"math"
	"strings"
	"testing"
)

const (
	testProfileId       = 1
	testStackLevel      = 0
	testInvalidNegative = -1
	testPurpose         = "TxDefaultProfile"
	testPurposeTx       = "TxProfile"
	testKind            = "Absolute"
	testKindRecurring   = "Recurring"
	testRecurrency      = "Daily"
	testValidFromStr    = "2024-01-01T00:00:00Z"
	testValidToStr      = "2024-12-31T23:59:59Z"
	testTxId            = 42
	testTxIdValid       = 100
	testLargeTxId       = 1000000000
	testIntegerOverflow = math.MaxInt32 + 1
	testBogus           = "Bogus"
	testTransactionId   = "TransactionId"
)

func validScheduleInput() ChargingScheduleInput {
	return ChargingScheduleInput{
		Duration:         nil,
		ChargingRateUnit: testRateUnitW,
		ChargingSchedulePeriod: []ChargingSchedulePeriodInput{
			{
				StartPeriod:  testStartPeriodZero,
				Limit:        testLimitDefault,
				NumberPhases: nil,
			},
		},
		MinChargingRate: nil,
		StartSchedule:   nil,
	}
}

func TestNewChargingProfile_AllValid(t *testing.T) {
	t.Parallel()

	txId := testTxId
	recurrKind := testRecurrency
	validFrom := testValidFromStr
	validTo := testValidToStr

	input := ChargingProfileInput{
		ChargingProfileId:      testProfileId,
		TransactionId:          &txId,
		StackLevel:             testStackLevel,
		ChargingProfilePurpose: testPurposeTx,
		ChargingProfileKind:    testKindRecurring,
		RecurrencyKind:         &recurrKind,
		ValidFrom:              &validFrom,
		ValidTo:                &validTo,
		ChargingSchedule:       validScheduleInput(),
	}

	profile, err := NewChargingProfile(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if profile.ChargingProfileId().Value() !=
		int32(testProfileId) {
		t.Errorf(
			ErrorMethodMismatch,
			"ChargingProfileId",
			profile.ChargingProfileId().Value(),
			testProfileId,
		)
	}

	if profile.TransactionId() == nil {
		t.Errorf(
			ErrorWantNonNil,
			testTransactionId,
		)
	}

	if profile.RecurrencyKind() == nil {
		t.Errorf(ErrorWantNonNil, "RecurrencyKind")
	}

	if profile.ValidFrom() == nil {
		t.Errorf(ErrorWantNonNil, "ValidFrom")
	}

	if profile.ValidTo() == nil {
		t.Errorf(ErrorWantNonNil, "ValidTo")
	}
}

func TestNewChargingProfile_RequiredOnly(t *testing.T) {
	t.Parallel()

	input := ChargingProfileInput{
		ChargingProfileId:      testProfileId,
		TransactionId:          nil,
		StackLevel:             testStackLevel,
		ChargingProfilePurpose: testPurpose,
		ChargingProfileKind:    testKind,
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule:       validScheduleInput(),
	}

	profile, err := NewChargingProfile(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if profile.TransactionId() != nil {
		t.Errorf(
			"TransactionId() = %v, want nil",
			profile.TransactionId(),
		)
	}

	if profile.RecurrencyKind() != nil {
		t.Errorf(
			"RecurrencyKind() = %v, want nil",
			profile.RecurrencyKind(),
		)
	}

	if profile.ValidFrom() != nil {
		t.Errorf(
			"ValidFrom() = %v, want nil",
			profile.ValidFrom(),
		)
	}

	if profile.ValidTo() != nil {
		t.Errorf(
			"ValidTo() = %v, want nil",
			profile.ValidTo(),
		)
	}
}

func TestNewChargingProfile_InvalidProfileId(t *testing.T) {
	t.Parallel()

	input := ChargingProfileInput{
		ChargingProfileId:      testIntegerOverflow,
		TransactionId:          nil,
		StackLevel:             testStackLevel,
		ChargingProfilePurpose: testPurpose,
		ChargingProfileKind:    testKind,
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule:       validScheduleInput(),
	}

	_, err := NewChargingProfile(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "invalid ChargingProfileId")
	}
}

func TestNewChargingProfile_InvalidStackLevel(t *testing.T) {
	t.Parallel()

	input := ChargingProfileInput{
		ChargingProfileId:      testProfileId,
		TransactionId:          nil,
		StackLevel:             testInvalidNegative,
		ChargingProfilePurpose: testPurpose,
		ChargingProfileKind:    testKind,
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule:       validScheduleInput(),
	}

	_, err := NewChargingProfile(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "negative StackLevel")
	}
}

func TestNewChargingProfile_InvalidPurpose(t *testing.T) {
	t.Parallel()

	input := ChargingProfileInput{
		ChargingProfileId:      testProfileId,
		TransactionId:          nil,
		StackLevel:             testStackLevel,
		ChargingProfilePurpose: testBogus,
		ChargingProfileKind:    testKind,
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule:       validScheduleInput(),
	}

	_, err := NewChargingProfile(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "invalid ChargingProfilePurpose")
	}
}

func TestNewChargingProfile_InvalidKind(t *testing.T) {
	t.Parallel()

	input := ChargingProfileInput{
		ChargingProfileId:      testProfileId,
		TransactionId:          nil,
		StackLevel:             testStackLevel,
		ChargingProfilePurpose: testPurpose,
		ChargingProfileKind:    testBogus,
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule:       validScheduleInput(),
	}

	_, err := NewChargingProfile(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "invalid ChargingProfileKind")
	}
}

func TestNewChargingProfile_InvalidRecurrencyKind(
	t *testing.T,
) {
	t.Parallel()

	recurrKind := testBogus
	input := ChargingProfileInput{
		ChargingProfileId:      testProfileId,
		TransactionId:          nil,
		StackLevel:             testStackLevel,
		ChargingProfilePurpose: testPurpose,
		ChargingProfileKind:    testKindRecurring,
		RecurrencyKind:         &recurrKind,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule:       validScheduleInput(),
	}

	_, err := NewChargingProfile(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "invalid RecurrencyKind")
	}
}

func TestNewChargingProfile_InvalidValidFrom(t *testing.T) {
	t.Parallel()

	validFrom := testNotADate
	input := ChargingProfileInput{
		ChargingProfileId:      testProfileId,
		TransactionId:          nil,
		StackLevel:             testStackLevel,
		ChargingProfilePurpose: testPurpose,
		ChargingProfileKind:    testKind,
		RecurrencyKind:         nil,
		ValidFrom:              &validFrom,
		ValidTo:                nil,
		ChargingSchedule:       validScheduleInput(),
	}

	_, err := NewChargingProfile(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "invalid ValidFrom")
	}
}

func TestNewChargingProfile_InvalidValidTo(t *testing.T) {
	t.Parallel()

	validTo := testNotADate
	input := ChargingProfileInput{
		ChargingProfileId:      testProfileId,
		TransactionId:          nil,
		StackLevel:             testStackLevel,
		ChargingProfilePurpose: testPurpose,
		ChargingProfileKind:    testKind,
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                &validTo,
		ChargingSchedule:       validScheduleInput(),
	}

	_, err := NewChargingProfile(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "invalid ValidTo")
	}
}

func TestNewChargingProfile_InvalidSchedule(t *testing.T) {
	t.Parallel()

	input := ChargingProfileInput{
		ChargingProfileId:      testProfileId,
		TransactionId:          nil,
		StackLevel:             testStackLevel,
		ChargingProfilePurpose: testPurpose,
		ChargingProfileKind:    testKind,
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule: ChargingScheduleInput{
			Duration:               nil,
			ChargingRateUnit:       "X",
			ChargingSchedulePeriod: []ChargingSchedulePeriodInput{},
			MinChargingRate:        nil,
			StartSchedule:          nil,
		},
	}

	_, err := NewChargingProfile(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "invalid ChargingSchedule")
	}
}

func TestNewChargingProfile_ValidTransactionId(
	t *testing.T,
) {
	t.Parallel()

	txId := testTxIdValid
	input := ChargingProfileInput{
		ChargingProfileId:      testProfileId,
		TransactionId:          &txId,
		StackLevel:             testStackLevel,
		ChargingProfilePurpose: testPurposeTx,
		ChargingProfileKind:    testKind,
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule:       validScheduleInput(),
	}

	profile, err := NewChargingProfile(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if profile.TransactionId() == nil {
		t.Fatalf(
			ErrorWantNonNil,
			testTransactionId,
		)
	}

	if profile.TransactionId().Value() !=
		int32(txId) {
		t.Errorf(
			ErrorMethodMismatch,
			testTransactionId,
			profile.TransactionId().Value(),
			txId,
		)
	}
}

func TestNewChargingProfile_InvalidTransactionId(
	t *testing.T,
) {
	t.Parallel()

	txId := testIntegerOverflow
	input := ChargingProfileInput{
		ChargingProfileId:      testProfileId,
		TransactionId:          &txId,
		StackLevel:             testStackLevel,
		ChargingProfilePurpose: testPurposeTx,
		ChargingProfileKind:    testKind,
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule:       validScheduleInput(),
	}

	_, err := NewChargingProfile(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "invalid TransactionId")
	}
}

func TestNewChargingProfile_StackLevelOverflow(
	t *testing.T,
) {
	t.Parallel()

	input := ChargingProfileInput{
		ChargingProfileId:      testProfileId,
		TransactionId:          nil,
		StackLevel:             testIntegerOverflow,
		ChargingProfilePurpose: testPurpose,
		ChargingProfileKind:    testKind,
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule:       validScheduleInput(),
	}

	_, err := NewChargingProfile(input)
	if err == nil {
		t.Fatalf(ErrorWantNil, "StackLevel overflow")
	}
}

func TestNewChargingProfile_InvalidSchedulePeriod(
	t *testing.T,
) {
	t.Parallel()

	input := ChargingProfileInput{
		ChargingProfileId:      testProfileId,
		TransactionId:          nil,
		StackLevel:             testStackLevel,
		ChargingProfilePurpose: testPurpose,
		ChargingProfileKind:    testKind,
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule: ChargingScheduleInput{
			Duration:         nil,
			ChargingRateUnit: testRateUnitW,
			ChargingSchedulePeriod: []ChargingSchedulePeriodInput{
				{
					StartPeriod:  testIntegerOverflow,
					Limit:        testLimitDefault,
					NumberPhases: nil,
				},
			},
			MinChargingRate: nil,
			StartSchedule:   nil,
		},
	}

	_, err := NewChargingProfile(input)
	if err == nil {
		t.Fatalf(
			ErrorWantNil,
			"invalid schedule period",
		)
	}
}

func TestChargingProfile_String_RequiredOnly(t *testing.T) {
	t.Parallel()

	input := ChargingProfileInput{
		ChargingProfileId:      testProfileId,
		TransactionId:          nil,
		StackLevel:             testStackLevel,
		ChargingProfilePurpose: testPurpose,
		ChargingProfileKind:    testKind,
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule:       validScheduleInput(),
	}

	profile, err := NewChargingProfile(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	expected := "ChargingProfile{Id: 1, Purpose: TxDefaultProfile, Kind: Absolute, StackLevel: 0}"
	if profile.String() != expected {
		t.Errorf(
			ErrorMethodMismatch,
			"ChargingProfile.String()",
			profile.String(),
			expected,
		)
	}
}

func TestChargingProfile_String_AllOptionals(t *testing.T) {
	t.Parallel()

	txId := testTxId
	recurrKind := testRecurrency
	validFrom := testValidFromStr
	validTo := testValidToStr

	input := ChargingProfileInput{
		ChargingProfileId:      testProfileId,
		TransactionId:          &txId,
		StackLevel:             testStackLevel,
		ChargingProfilePurpose: testPurposeTx,
		ChargingProfileKind:    testKindRecurring,
		RecurrencyKind:         &recurrKind,
		ValidFrom:              &validFrom,
		ValidTo:                &validTo,
		ChargingSchedule:       validScheduleInput(),
	}

	profile, err := NewChargingProfile(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	expected := "ChargingProfile{Id: 1, Purpose: TxProfile, Kind: Recurring, StackLevel: 0, TransactionId: 42, RecurrencyKind: Daily, ValidFrom: 2024-01-01T00:00:00Z, ValidTo: 2024-12-31T23:59:59Z}"
	if profile.String() != expected {
		t.Errorf(
			ErrorMethodMismatch,
			"ChargingProfile.String()",
			profile.String(),
			expected,
		)
	}
}

func TestChargingProfile_Getters(t *testing.T) {
	t.Parallel()

	txId := testTxId
	recurrKind := testRecurrency
	validFrom := testValidFromStr
	validTo := testValidToStr

	input := ChargingProfileInput{
		ChargingProfileId:      testProfileId,
		TransactionId:          &txId,
		StackLevel:             testStackLevel,
		ChargingProfilePurpose: testPurposeTx,
		ChargingProfileKind:    testKindRecurring,
		RecurrencyKind:         &recurrKind,
		ValidFrom:              &validFrom,
		ValidTo:                &validTo,
		ChargingSchedule:       validScheduleInput(),
	}

	profile, err := NewChargingProfile(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if profile.StackLevel().Value() !=
		int32(testStackLevel) {
		t.Errorf(
			ErrorMethodMismatch,
			"StackLevel",
			profile.StackLevel().Value(),
			testStackLevel,
		)
	}

	purpose := ChargingProfilePurposeType(testPurposeTx)
	if profile.ChargingProfilePurpose() != purpose {
		t.Errorf(
			ErrorMethodMismatch,
			"ChargingProfilePurpose",
			profile.ChargingProfilePurpose(),
			purpose,
		)
	}

	kind := ChargingProfileKindType(testKindRecurring)
	if profile.ChargingProfileKind() != kind {
		t.Errorf(
			ErrorMethodMismatch,
			"ChargingProfileKind",
			profile.ChargingProfileKind(),
			kind,
		)
	}

	_ = profile.ChargingSchedule()
}

func TestNewChargingProfile_LargeIds(t *testing.T) {
	t.Parallel()

	txId := testLargeTxId

	input := ChargingProfileInput{
		ChargingProfileId:      testLargeTxId,
		TransactionId:          &txId,
		StackLevel:             testStackLevel,
		ChargingProfilePurpose: testPurposeTx,
		ChargingProfileKind:    testKind,
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule:       validScheduleInput(),
	}

	profile, err := NewChargingProfile(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if got := profile.ChargingProfileId().Value(); got != testLargeTxId {
		t.Errorf(ErrorMethodMismatch, "ChargingProfileId", got, testLargeTxId)
	}

	if got := profile.TransactionId().Value(); got != testLargeTxId {
		t.Errorf(ErrorMethodMismatch, testTransactionId, got, testLargeTxId)
	}
}

func TestNewChargingProfile_TransactionIdNeedsTxProfile(t *testing.T) {
	t.Parallel()

	purposes := []string{"ChargePointMaxProfile", "TxDefaultProfile"}

	for _, purpose := range purposes {
		t.Run(purpose, func(t *testing.T) {
			t.Parallel()

			txId := testTxId

			_, err := NewChargingProfile(ChargingProfileInput{
				ChargingProfileId:      testProfileId,
				TransactionId:          &txId,
				StackLevel:             testStackLevel,
				ChargingProfilePurpose: purpose,
				ChargingProfileKind:    testKind,
				RecurrencyKind:         nil,
				ValidFrom:              nil,
				ValidTo:                nil,
				ChargingSchedule:       validScheduleInput(),
			})
			if !errors.Is(err, ErrInvalidValue) {
				t.Errorf("NewChargingProfile(TransactionId, %s) error = %v, want ErrInvalidValue", purpose, err)
			}
		})
	}
}

func TestNewChargingProfile_TxProfileWithoutTransactionId(t *testing.T) {
	t.Parallel()

	// RemoteStartTransaction sends a TxProfile before the transaction
	// exists, so TransactionId stays optional for TxProfile.
	_, err := NewChargingProfile(ChargingProfileInput{
		ChargingProfileId:      testProfileId,
		TransactionId:          nil,
		StackLevel:             testStackLevel,
		ChargingProfilePurpose: testPurposeTx,
		ChargingProfileKind:    testKind,
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule:       validScheduleInput(),
	})
	if err != nil {
		t.Errorf("NewChargingProfile(TxProfile, no TransactionId) error = %v, want nil", err)
	}
}

func TestNewChargingProfile_RecurringWithoutRecurrencyKind(t *testing.T) {
	t.Parallel()

	profile, err := NewChargingProfile(ChargingProfileInput{
		ChargingProfileId:      testProfileId,
		TransactionId:          nil,
		StackLevel:             testStackLevel,
		ChargingProfilePurpose: testPurpose,
		ChargingProfileKind:    testKindRecurring,
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule:       validScheduleInput(),
	})
	if err != nil {
		t.Fatalf("NewChargingProfile(Recurring, no RecurrencyKind) error = %v, want nil", err)
	}

	if profile.RecurrencyKind() != nil {
		t.Errorf("RecurrencyKind() = %v, want nil", profile.RecurrencyKind())
	}
}

func TestNewChargingProfile_RecurrencyKindWithRecurring(t *testing.T) {
	t.Parallel()

	for _, recurr := range []string{"Daily", "Weekly"} {
		t.Run(recurr, func(t *testing.T) {
			t.Parallel()

			recurrKind := recurr

			profile, err := NewChargingProfile(ChargingProfileInput{
				ChargingProfileId:      testProfileId,
				TransactionId:          nil,
				StackLevel:             testStackLevel,
				ChargingProfilePurpose: testPurpose,
				ChargingProfileKind:    testKindRecurring,
				RecurrencyKind:         &recurrKind,
				ValidFrom:              nil,
				ValidTo:                nil,
				ChargingSchedule:       validScheduleInput(),
			})
			if err != nil {
				t.Fatalf("NewChargingProfile(Recurring, %s) error = %v, want nil", recurr, err)
			}

			if got := profile.RecurrencyKind(); got == nil || got.String() != recurr {
				t.Errorf("RecurrencyKind() = %v, want %s", got, recurr)
			}
		})
	}
}

func TestNewChargingProfile_RecurrencyKindOnlyWithRecurring(t *testing.T) {
	t.Parallel()

	for _, kind := range []string{"Absolute", "Relative"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()

			recurrKind := testRecurrency

			_, err := NewChargingProfile(ChargingProfileInput{
				ChargingProfileId:      testProfileId,
				TransactionId:          nil,
				StackLevel:             testStackLevel,
				ChargingProfilePurpose: testPurpose,
				ChargingProfileKind:    kind,
				RecurrencyKind:         &recurrKind,
				ValidFrom:              nil,
				ValidTo:                nil,
				ChargingSchedule:       validScheduleInput(),
			})
			if !errors.Is(err, ErrInvalidValue) {
				t.Errorf("NewChargingProfile(%s, RecurrencyKind) error = %v, want ErrInvalidValue", kind, err)
			}

			if err != nil && !strings.Contains(err.Error(), "recurrencyKind") {
				t.Errorf("error = %v, want it to name recurrencyKind", err)
			}
		})
	}
}

// TestNewChargingProfile_NegativeIds checks that chargingProfileId and
// transactionId accept negative values. 7.8 types both as integer and
// states no range for them, unlike stackLevel ("integer >= 0").
func TestNewChargingProfile_NegativeIds(t *testing.T) {
	t.Parallel()

	txId := testInvalidNegative
	input := ChargingProfileInput{
		ChargingProfileId:      testInvalidNegative,
		TransactionId:          &txId,
		StackLevel:             testStackLevel,
		ChargingProfilePurpose: testPurposeTx,
		ChargingProfileKind:    testKind,
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule:       validScheduleInput(),
	}

	profile, err := NewChargingProfile(input)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	if got := profile.ChargingProfileId().Value(); got != testInvalidNegative {
		t.Errorf(ErrorMethodMismatch, "ChargingProfileId", got, testInvalidNegative)
	}

	if got := profile.TransactionId().Value(); got != testInvalidNegative {
		t.Errorf(ErrorMethodMismatch, testTransactionId, got, testInvalidNegative)
	}
}
