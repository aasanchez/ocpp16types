//go:build fuzz

package testsfuzz

import (
	"errors"
	"testing"

	st "github.com/aasanchez/ocpp16types"
)

// FuzzParseEnum checks that every Parse<Enum> function accepts input if and
// only if IsValid accepts the same string, returns the input unchanged on
// success, and returns the zero value on failure. The error wraps
// ErrEmptyValue for an empty input and ErrInvalidValue for any other input.
func FuzzParseEnum(f *testing.F) {
	f.Add("Accepted")
	f.Add("accepted")
	f.Add("")
	f.Add(" Available")
	f.Add("Energy.Active.Import.Register")
	f.Add("kWh")
	f.Add("KWH")
	f.Add("L1-N")
	f.Add("UnknownVendorId")

	f.Fuzz(func(t *testing.T, input string) {
		checkParse(t, input, st.ParseAuthorizationStatus)
		checkParse(t, input, st.ParseAvailabilityStatus)
		checkParse(t, input, st.ParseAvailabilityType)
		checkParse(t, input, st.ParseCancelReservationStatus)
		checkParse(t, input, st.ParseChargePointErrorCode)
		checkParse(t, input, st.ParseChargePointStatus)
		checkParse(t, input, st.ParseChargingProfileKindType)
		checkParse(t, input, st.ParseChargingProfilePurposeType)
		checkParse(t, input, st.ParseChargingProfileStatus)
		checkParse(t, input, st.ParseChargingRateUnitType)
		checkParse(t, input, st.ParseClearCacheStatus)
		checkParse(t, input, st.ParseClearChargingProfileStatus)
		checkParse(t, input, st.ParseConfigurationStatus)
		checkParse(t, input, st.ParseDataTransferStatus)
		checkParse(t, input, st.ParseDiagnosticsStatus)
		checkParse(t, input, st.ParseFirmwareStatus)
		checkParse(t, input, st.ParseGetCompositeScheduleStatus)
		checkParse(t, input, st.ParseLocation)
		checkParse(t, input, st.ParseMeasurand)
		checkParse(t, input, st.ParseMessageTrigger)
		checkParse(t, input, st.ParsePhase)
		checkParse(t, input, st.ParseReadingContext)
		checkParse(t, input, st.ParseReason)
		checkParse(t, input, st.ParseRecurrencyKindType)
		checkParse(t, input, st.ParseRegistrationStatus)
		checkParse(t, input, st.ParseRemoteStartStopStatus)
		checkParse(t, input, st.ParseReservationStatus)
		checkParse(t, input, st.ParseResetStatus)
		checkParse(t, input, st.ParseResetType)
		checkParse(t, input, st.ParseTriggerMessageStatus)
		checkParse(t, input, st.ParseUnitOfMeasure)
		checkParse(t, input, st.ParseUnlockStatus)
		checkParse(t, input, st.ParseUpdateStatus)
		checkParse(t, input, st.ParseUpdateType)
		checkParse(t, input, st.ParseValueFormat)
	})
}

// checkParse compares one Parse<Enum> function with the IsValid method of
// its type for the same input.
func checkParse[T interface {
	~string
	IsValid() bool
}](
	t *testing.T,
	input string,
	parse func(string) (T, error),
) {
	t.Helper()

	value, err := parse(input)
	valid := T(input).IsValid()

	if valid {
		if err != nil {
			t.Fatalf("Parse(%q) error = %v, want nil", input, err)
		}

		if string(value) != input {
			t.Fatalf("Parse(%q) = %q, want input unchanged", input, value)
		}

		return
	}

	if input == "" {
		if !errors.Is(err, st.ErrEmptyValue) ||
			errors.Is(err, st.ErrInvalidValue) {
			t.Fatalf(
				"Parse(%q) error = %v, want ErrEmptyValue only",
				input,
				err,
			)
		}
	} else if !errors.Is(err, st.ErrInvalidValue) || errors.Is(err, st.ErrEmptyValue) {
		t.Fatalf("Parse(%q) error = %v, want ErrInvalidValue only", input, err)
	}

	if value != "" {
		t.Fatalf("Parse(%q) = %q, want zero value on error", input, value)
	}
}
