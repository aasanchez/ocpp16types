//go:build !functional && !integration

package ocpp16types_test

import (
	"errors"
	"testing"

	st "github.com/evcorehq/ocpp16types"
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
		checkSecurityParse(t, input)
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

	if T(input).IsValid() {
		checkParseAccepted(t, input, string(value), err)

		return
	}

	wantErr, otherErr := st.ErrInvalidValue, st.ErrEmptyValue
	if input == "" {
		wantErr, otherErr = st.ErrEmptyValue, st.ErrInvalidValue
	}

	if !errors.Is(err, wantErr) || errors.Is(err, otherErr) {
		t.Fatalf("Parse(%q) error = %v, want %v only", input, err, wantErr)
	}

	if value != "" {
		t.Fatalf("Parse(%q) = %q, want zero value on error", input, value)
	}
}

// checkParseAccepted checks that a Parse<Enum> function returned a valid
// input unchanged and no error.
func checkParseAccepted(t *testing.T, input, value string, err error) {
	t.Helper()

	if err != nil {
		t.Fatalf("Parse(%q) error = %v, want nil", input, err)
	}

	if value != input {
		t.Fatalf("Parse(%q) = %q, want input unchanged", input, value)
	}
}

// checkSecurityParse runs checkParse with input on every Parse function of
// the Security Whitepaper enumerations.
func checkSecurityParse(t *testing.T, input string) {
	t.Helper()

	checkParse(t, input, st.ParseCertificateSignedStatusEnumType)
	checkParse(t, input, st.ParseCertificateStatusEnumType)
	checkParse(t, input, st.ParseCertificateUseEnumType)
	checkParse(t, input, st.ParseDeleteCertificateStatusEnumType)
	checkParse(t, input, st.ParseFirmwareStatusEnumType)
	checkParse(t, input, st.ParseGenericStatusEnumType)
	checkParse(t, input, st.ParseGetInstalledCertificateStatusEnumType)
	checkParse(t, input, st.ParseHashAlgorithmEnumType)
	checkParse(t, input, st.ParseLogEnumType)
	checkParse(t, input, st.ParseLogStatusEnumType)
	checkParse(t, input, st.ParseMessageTriggerEnumType)
	checkParse(t, input, st.ParseTriggerMessageStatusEnumType)
	checkParse(t, input, st.ParseUpdateFirmwareStatusEnumType)
	checkParse(t, input, st.ParseUploadLogStatusEnumType)
}
