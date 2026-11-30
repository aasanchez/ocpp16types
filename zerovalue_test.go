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

	for i, wanted := range want {
		if found[i].Field != wanted.field {
			t.Errorf(
				"error %d Field = %q, want %q",
				i,
				found[i].Field,
				wanted.field,
			)
		}

		if !errors.Is(found[i], wanted.sentry) {
			t.Errorf(
				"error %d = %v, want it to wrap %v",
				i,
				found[i],
				wanted.sentry,
			)
		}

		if found[i].Section != wanted.section {
			t.Errorf("error %d Section = %q, want %q",
				i, found[i].Section, wanted.section)
		}
	}
}

func TestValidate_IdTagInfoZeroValue(t *testing.T) {
	t.Parallel()

	err := IdTagInfo{}.validate()

	requireValidationError(t, err, ValidationError{
		Field:   fieldStatus,
		Type:    typeAuthorizationStatus,
		Value:   "",
		Rule:    idTagInfoStatusRule,
		Section: sectionIdTagInfo,
		Err:     ErrEmptyValue,
	})
}

func TestValidate_IdTagInfoNotAValue(t *testing.T) {
	t.Parallel()

	err := IdTagInfo{status: testUnknownValue}.validate()

	requireValidationError(t, err, ValidationError{
		Field:   fieldStatus,
		Type:    typeAuthorizationStatus,
		Value:   testUnknownValue,
		Rule:    "not a value of the AuthorizationStatus enumeration",
		Section: sectionAuthorizationStatus,
		Err:     ErrInvalidValue,
	})
}

func TestValidate_IdTagInfoFromConstructor(t *testing.T) {
	t.Parallel()

	expiry := mustDateTime(t, "2025-01-01T00:00:00Z")
	parent := mustIdToken(t, "PARENT")

	for _, fields := range []IdTagInfoFields{
		{
			ExpiryDate:  nil,
			ParentIdTag: nil,
			Status:      AuthorizationStatusAccepted,
		},
		{
			ExpiryDate:  &expiry,
			ParentIdTag: nil,
			Status:      AuthorizationStatusAccepted,
		},
		{
			ExpiryDate:  nil,
			ParentIdTag: &parent,
			Status:      AuthorizationStatusAccepted,
		},
	} {
		info, err := NewIdTagInfo(fields)
		if err != nil {
			t.Fatalf("NewIdTagInfo() error = %v", err)
		}

		err = info.validate()
		if err != nil {
			t.Errorf("%v.validate() = %v, want nil", info, err)
		}
	}
}

func TestValidate_MeterValueZeroValue(t *testing.T) {
	t.Parallel()

	err := MeterValue{}.validate()

	requireValidationError(t, err, ValidationError{
		Field:   fieldSampledValue,
		Type:    typeSampledValue,
		Value:   "",
		Rule:    sampledValueRequiredRule,
		Section: sectionMeterValue,
		Err:     ErrEmptyValue,
	})
}

func TestValidate_MeterValueFromConstructor(t *testing.T) {
	t.Parallel()

	meterValue, err := NewMeterValue(MeterValueFields{
		Timestamp:    mustDateTime(t, "2025-01-01T00:00:00Z"),
		SampledValue: []SampledValue{mustSampledValue(t, "100")},
	})
	if err != nil {
		t.Fatalf("NewMeterValue() error = %v", err)
	}

	err = meterValue.validate()
	if err != nil {
		t.Errorf("validate() = %v, want nil", err)
	}
}

func TestValidate_ChargingScheduleZeroValue(t *testing.T) {
	t.Parallel()

	err := ChargingSchedule{}.validate()

	requireValidateErrors(t, err, []wantField{
		{fieldChargingRateUnit, ErrEmptyValue, chargingScheduleSection},
		{fieldChargingSchedulePeriod, ErrEmptyValue, chargingScheduleSection},
	})
}

func TestValidate_ChargingScheduleNotAUnit(t *testing.T) {
	t.Parallel()

	err := ChargingSchedule{
		duration:         nil,
		startSchedule:    nil,
		chargingRateUnit: "kW",
		chargingSchedulePeriod: []ChargingSchedulePeriod{
			mustPeriod(t, sampleZero, "16"),
		},
		minChargingRate: nil,
	}.validate()

	requireValidateErrors(t, err, []wantField{
		{fieldChargingRateUnit, ErrInvalidValue, "7.12"},
	})
}
