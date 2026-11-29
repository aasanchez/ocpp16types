package ocpp16types

import (
	"errors"
	"testing"
)

// wantField is one expected *ValidationError of a Validate call.
type wantField struct {
	field   string
	sentry  error
	section string
}

// requireValidateErrors checks that err holds one *ValidationError for each
// entry of want, in order, with the same Field, sentinel and Section.
func requireValidateErrors(t *testing.T, err error, want []wantField) {
	t.Helper()

	found := ValidationErrors(err)
	if len(found) != len(want) {
		t.Fatalf("ValidationErrors(%v) has %d errors, want %d",
			err, len(found), len(want))
	}

	for i, w := range want {
		if found[i].Field != w.field {
			t.Errorf("error %d Field = %q, want %q", i, found[i].Field, w.field)
		}

		if !errors.Is(found[i], w.sentry) {
			t.Errorf("error %d = %v, want it to wrap %v", i, found[i], w.sentry)
		}

		if found[i].Section != w.section {
			t.Errorf("error %d Section = %q, want %q",
				i, found[i].Section, w.section)
		}
	}
}

func TestValidate_IdTagInfoZeroValue(t *testing.T) {
	t.Parallel()

	err := IdTagInfo{}.validate()

	requireValidationError(t, err, ValidationError{
		Field:   "status",
		Type:    "AuthorizationStatus",
		Value:   "",
		Rule:    idTagInfoStatusRule,
		Section: "7.27",
		Err:     ErrEmptyValue,
	})
}

func TestValidate_IdTagInfoNotAValue(t *testing.T) {
	t.Parallel()

	err := IdTagInfo{status: "Bogus"}.validate()

	requireValidationError(t, err, ValidationError{
		Field:   "status",
		Type:    "AuthorizationStatus",
		Value:   "Bogus",
		Rule:    "not a value of the AuthorizationStatus enumeration",
		Section: "7.2",
		Err:     ErrInvalidValue,
	})
}

func TestValidate_IdTagInfoFromConstructor(t *testing.T) {
	t.Parallel()

	info, err := NewIdTagInfo(AuthorizationStatusAccepted)
	if err != nil {
		t.Fatalf("NewIdTagInfo() error = %v", err)
	}

	parentTag, err := NewCiString20Type("PARENT")
	if err != nil {
		t.Fatalf("NewCiString20Type() error = %v", err)
	}

	parent := NewIdToken(parentTag)

	expiry, err := NewDateTime("2025-01-01T00:00:00Z")
	if err != nil {
		t.Fatalf("NewDateTime() error = %v", err)
	}

	for _, value := range []IdTagInfo{
		info,
		info.WithExpiryDate(expiry),
		info.WithParentIdTag(parent),
	} {
		if err := value.validate(); err != nil {
			t.Errorf("%v.validate() = %v, want nil", value, err)
		}
	}
}

func TestValidate_MeterValueZeroValue(t *testing.T) {
	t.Parallel()

	err := MeterValue{}.validate()

	requireValidationError(t, err, ValidationError{
		Field:   "sampledValue",
		Type:    "SampledValue",
		Value:   "",
		Rule:    sampledValueRequiredRule,
		Section: "7.33",
		Err:     ErrEmptyValue,
	})
}

func TestValidate_MeterValueFromConstructor(t *testing.T) {
	t.Parallel()

	meterValue, err := NewMeterValue(MeterValueInput{
		Timestamp:    "2025-01-01T00:00:00Z",
		SampledValue: []SampledValueInput{{Value: "100"}},
	})
	if err != nil {
		t.Fatalf("NewMeterValue() error = %v", err)
	}

	if err := meterValue.validate(); err != nil {
		t.Errorf("validate() = %v, want nil", err)
	}
}

func TestValidate_ChargingScheduleZeroValue(t *testing.T) {
	t.Parallel()

	err := ChargingSchedule{}.validate()

	requireValidateErrors(t, err, []wantField{
		{"chargingRateUnit", ErrEmptyValue, "7.13"},
		{"chargingSchedulePeriod", ErrEmptyValue, "7.13"},
	})
}

func TestValidate_ChargingScheduleNotAUnit(t *testing.T) {
	t.Parallel()

	period, err := NewChargingSchedulePeriod(ChargingSchedulePeriodInput{
		StartPeriod: 0,
		Limit:       16,
	})
	if err != nil {
		t.Fatalf("NewChargingSchedulePeriod() error = %v", err)
	}

	err = ChargingSchedule{
		chargingRateUnit:       "kW",
		chargingSchedulePeriod: []ChargingSchedulePeriod{period},
	}.validate()

	requireValidateErrors(t, err, []wantField{
		{"chargingRateUnit", ErrInvalidValue, "7.12"},
	})
}

func TestValidate_ChargingProfileZeroValue(t *testing.T) {
	t.Parallel()

	err := ChargingProfile{}.validate()

	requireValidateErrors(t, err, []wantField{
		{"chargingProfilePurpose", ErrEmptyValue, "7.8"},
		{"chargingProfileKind", ErrEmptyValue, "7.8"},
		{"chargingSchedule.chargingRateUnit", ErrEmptyValue, "7.13"},
		{"chargingSchedule.chargingSchedulePeriod", ErrEmptyValue, "7.13"},
	})
}

func TestValidate_ChargingProfileFromConstructor(t *testing.T) {
	t.Parallel()

	profile, err := NewChargingProfile(ChargingProfileInput{
		ChargingProfileId:      1,
		StackLevel:             0,
		ChargingProfilePurpose: "TxDefaultProfile",
		ChargingProfileKind:    "Absolute",
		ChargingSchedule: ChargingScheduleInput{
			ChargingRateUnit: "A",
			ChargingSchedulePeriod: []ChargingSchedulePeriodInput{
				{StartPeriod: 0, Limit: 16},
			},
		},
	})
	if err != nil {
		t.Fatalf("NewChargingProfile() error = %v", err)
	}

	if err := profile.validate(); err != nil {
		t.Errorf("validate() = %v, want nil", err)
	}

	if err := profile.ChargingSchedule().validate(); err != nil {
		t.Errorf("ChargingSchedule().validate() = %v, want nil", err)
	}
}
