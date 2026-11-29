package ocpp16types

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestErrEmptyValue_NotNil(t *testing.T) {
	t.Parallel()

	if ErrEmptyValue == nil {
		t.Fatal("ErrEmptyValue should not be nil")
	}
}

func TestErrInvalidValue_NotNil(t *testing.T) {
	t.Parallel()

	if ErrInvalidValue == nil {
		t.Fatal("ErrInvalidValue should not be nil")
	}
}

func TestErrEmptyValue_Message(t *testing.T) {
	t.Parallel()

	expected := "value cannot be empty"
	if ErrEmptyValue.Error() != expected {
		t.Errorf("error message mismatch: want %q, got %q",
			expected, ErrEmptyValue.Error())
	}
}

func TestErrInvalidValue_Message(t *testing.T) {
	t.Parallel()

	expected := "invalid value"
	if ErrInvalidValue.Error() != expected {
		t.Errorf("error message mismatch: want %q, got %q",
			expected, ErrInvalidValue.Error())
	}
}

func TestValidationError_Error(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  ValidationError
		want string
	}{
		{
			name: "all parts",
			err: ValidationError{
				Field:   "limit",
				Type:    "decimal",
				Value:   "8.15",
				Rule:    "Accepts at most one digit fraction (e.g. 8.1)",
				Section: "7.14",
				Err:     ErrInvalidValue,
			},
			want: `limit: invalid value (4 bytes): Accepts at most one digit ` +
				`fraction (e.g. 8.1) (decimal, OCPP 1.6 section 7.14)`,
		},
		{
			name: "empty value leaves out the value",
			err: ValidationError{
				Field:   "sampledValue",
				Type:    "SampledValue",
				Value:   "",
				Rule:    "Required. One or more measured values",
				Section: "7.33",
				Err:     ErrEmptyValue,
			},
			want: "sampledValue: value cannot be empty: Required. One or " +
				"more measured values (SampledValue, OCPP 1.6 section 7.33)",
		},
		{
			name: "no field and no section",
			err: ValidationError{
				Field:   "",
				Type:    "integer",
				Value:   "2147483648",
				Rule:    "a signed 32-bit integer",
				Section: "",
				Err:     ErrInvalidValue,
			},
			want: `invalid value (10 bytes): a signed 32-bit integer (integer)`,
		},
		{
			name: "section without type",
			err: ValidationError{
				Field:   "x",
				Type:    "",
				Value:   "y",
				Rule:    "",
				Section: "7.8",
				Err:     ErrInvalidValue,
			},
			want: `x: invalid value (1 byte) (OCPP 1.6 section 7.8)`,
		},
		{
			name: "no parts",
			err: ValidationError{
				Field: "", Type: "", Value: "", Rule: "", Section: "", Err: nil,
			},
			want: ` (0 bytes)`,
		},
		{
			name: "idTag value is left out",
			err: ValidationError{
				Field:   "idTag",
				Type:    "CiString20Type",
				Value:   "04A1B2C3D4E5F6A7B8C9D0",
				Rule:    "a case insensitive string with a maximum length of 20 characters",
				Section: "7.15",
				Err:     ErrInvalidValue,
			},
			want: "idTag: invalid value (22 bytes): a case insensitive string " +
				"with a maximum length of 20 characters " +
				"(CiString20Type, OCPP 1.6 section 7.15)",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.err.Error(); got != tc.want {
				t.Errorf(ErrorMethodMismatch, "Error()", got, tc.want)
			}
		})
	}
}

func TestValidationError_ErrorsIsAndAs(t *testing.T) {
	t.Parallel()

	_, err := NewCiString20Type("RFID\tTAG")

	if !errors.Is(err, ErrInvalidValue) {
		t.Errorf("errors.Is(%v, ErrInvalidValue) = false, want true", err)
	}

	if errors.Is(err, ErrEmptyValue) {
		t.Errorf("errors.Is(%v, ErrEmptyValue) = true, want false", err)
	}

	var validationErr *ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("errors.As(%v, *ValidationError) = false, want true", err)
	}

	if validationErr.Section != "2.2" {
		t.Errorf(ErrorMethodMismatch, "Section", validationErr.Section, "2.2")
	}
}

func TestValidationErrors_Nil(t *testing.T) {
	t.Parallel()

	if got := ValidationErrors(nil); got != nil {
		t.Errorf(ErrorMethodMismatch, "ValidationErrors(nil)", got, nil)
	}
}

func TestValidationErrors_NoValidationError(t *testing.T) {
	t.Parallel()

	if got := ValidationErrors(ErrInvalidValue); got != nil {
		t.Errorf(ErrorMethodMismatch, "ValidationErrors(ErrInvalidValue)", got, nil)
	}
}

func TestValidationErrors_JoinedAndWrapped(t *testing.T) {
	t.Parallel()

	first := invalidValue("a", "integer", "1", "rule", "7.8")
	second := emptyValue("b", "SampledValue", "rule", "7.33")
	err := fmt.Errorf("context: %w", errors.Join(first, second, ErrInvalidValue))

	got := ValidationErrors(err)
	if len(got) != 2 || got[0] != first || got[1] != second {
		t.Errorf(ErrorMethodMismatch, "ValidationErrors", got, []*ValidationError{first, second})
	}
}

func TestInField(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		field string
		inner string
		want  string
	}{
		{name: "empty field", field: "limit", inner: "", want: "limit"},
		{name: "nested field", field: "chargingSchedule", inner: "duration", want: "chargingSchedule.duration"},
		{
			name:  "index",
			field: "chargingSchedulePeriod",
			inner: "[0].limit",
			want:  "chargingSchedulePeriod[0].limit",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			validationErr := invalidValue(tc.inner, "integer", "1", "rule", "7.8")

			err := inField(tc.field, validationErr)
			if !errors.Is(err, validationErr) {
				t.Fatalf("inField returned %v, want the same error", err)
			}

			if validationErr.Field != tc.want {
				t.Errorf(ErrorMethodMismatch, "Field", validationErr.Field, tc.want)
			}
		})
	}
}

func TestInField_Nil(t *testing.T) {
	t.Parallel()

	if err := inField("limit", nil); err != nil {
		t.Errorf(ErrorMethodMismatch, "inField(nil)", err, nil)
	}
}

func TestNewChargingProfile_ValidationErrorPaths(t *testing.T) {
	t.Parallel()

	transactionId := 7
	_, err := NewChargingProfile(ChargingProfileInput{
		ChargingProfileId:      1,
		TransactionId:          &transactionId,
		StackLevel:             -1,
		ChargingProfilePurpose: string(ChargingProfilePurposeTxDefaultProfile),
		ChargingProfileKind:    string(ChargingProfileKindAbsolute),
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule: ChargingScheduleInput{
			Duration:         nil,
			ChargingRateUnit: "kW",
			ChargingSchedulePeriod: []ChargingSchedulePeriodInput{
				{StartPeriod: 0, Limit: "8.15", NumberPhases: nil},
			},
			MinChargingRate: nil,
			StartSchedule:   nil,
		},
	})

	want := []ValidationError{
		{
			Field: "stackLevel", Type: "integer", Value: "-1",
			Rule: "integer >= 0", Section: "7.8", Err: ErrInvalidValue,
		},
		{
			Field: "chargingSchedule.chargingRateUnit", Type: "ChargingRateUnitType", Value: "kW",
			Rule:    "not a value of the ChargingRateUnitType enumeration",
			Section: "7.12", Err: ErrInvalidValue,
		},
		{
			Field: "chargingSchedule.chargingSchedulePeriod[0].limit", Type: "decimal", Value: "8.15",
			Rule:    "Accepts at most one digit fraction (e.g. 8.1)",
			Section: "7.14", Err: ErrInvalidValue,
		},
		{
			Field: "transactionId", Type: "integer", Value: "7",
			Rule:    "Only valid if ChargingProfilePurpose is set to TxProfile",
			Section: "7.8", Err: ErrInvalidValue,
		},
	}

	got := ValidationErrors(err)
	if len(got) != len(want) {
		t.Fatalf("ValidationErrors(%v) has %d errors, want %d", err, len(got), len(want))
	}

	for i := range want {
		if *got[i] != want[i] {
			t.Errorf("ValidationErrors[%d] = %#v, want %#v", i, *got[i], want[i])
		}
	}
}

func TestNewChargingSchedulePeriod_ReportsEveryField(t *testing.T) {
	t.Parallel()

	numberPhases := integerMax + 1
	_, err := NewChargingSchedulePeriod(ChargingSchedulePeriodInput{
		StartPeriod:  integerMin - 1,
		Limit:        "8.15",
		NumberPhases: &numberPhases,
	})

	assertFields(t, err, []string{"startPeriod", "limit", "numberPhases"})
}

func TestNewAuthorizationData_ReportsEveryField(t *testing.T) {
	t.Parallel()

	expiryDate := "not a date"
	parentIdTag := "PARENT\tTAG"
	_, err := NewAuthorizationData(AuthorizationDataInput{
		IdTag: "THIS-ID-TAG-IS-TOO-LONG",
		IdTagInfo: &IdTagInfoInput{
			Status:      "Bogus",
			ExpiryDate:  &expiryDate,
			ParentIdTag: &parentIdTag,
		},
	})

	assertFields(t, err, []string{
		"idTag",
		"idTagInfo.status",
		"idTagInfo.expiryDate",
		"idTagInfo.parentIdTag",
	})
}

func TestNewAuthorizationData_ErrorTextHidesIdTag(t *testing.T) {
	t.Parallel()

	const idTag = "THIS-ID-TAG-IS-TOO-LONG"

	parentIdTag := "PARENT\tTAG"
	_, err := NewAuthorizationData(AuthorizationDataInput{
		IdTag: idTag,
		IdTagInfo: &IdTagInfoInput{
			Status:      "Accepted",
			ExpiryDate:  nil,
			ParentIdTag: &parentIdTag,
		},
	})
	if err == nil {
		t.Fatalf(ErrorWantNonNil, "idTag")
	}

	text := err.Error()
	for _, secret := range []string{idTag, parentIdTag, "PARENT"} {
		if strings.Contains(text, secret) {
			t.Errorf("Error() = %q, must not contain %q", text, secret)
		}
	}

	got := ValidationErrors(err)
	if len(got) != 2 {
		t.Fatalf("ValidationErrors(err) has %d errors, want 2", len(got))
	}

	if got[0].Value != idTag {
		t.Errorf("ValidationErrors[0].Value = %q, want %q", got[0].Value, idTag)
	}

	if got[1].Value != parentIdTag {
		t.Errorf("ValidationErrors[1].Value = %q, want %q", got[1].Value, parentIdTag)
	}
}

func TestValidationError_ErrorTextHasNoLongValue(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("A", 1<<20)

	_, err := NewCiString20Type(long)
	if err == nil {
		t.Fatalf(ErrorWantNonNil, "NewCiString20Type")
	}

	if len(err.Error()) > 200 {
		t.Errorf("len(Error()) = %d, want at most 200", len(err.Error()))
	}

	if !strings.Contains(err.Error(), "(1048576 bytes)") {
		t.Errorf("Error() = %q, want the byte count", err.Error())
	}

	if got := ValidationErrors(err)[0].Value; got != long {
		t.Errorf("Value has %d bytes, want %d", len(got), len(long))
	}
}

// assertFields checks that err holds one *ValidationError for each field in
// want, in order.
func assertFields(t *testing.T, err error, want []string) {
	t.Helper()

	got := ValidationErrors(err)
	if len(got) != len(want) {
		t.Fatalf("ValidationErrors(%v) has %d errors, want %d", err, len(got), len(want))
	}

	for i, field := range want {
		if got[i].Field != field {
			t.Errorf("ValidationErrors[%d].Field = %q, want %q", i, got[i].Field, field)
		}
	}
}
