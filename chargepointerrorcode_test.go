//go:build !functional && !integration

package ocpp16types

import (
	"testing"
)

const (
	errCodeNoErrorStr              = "NoError"
	errCodeConnectorLockFailureStr = "ConnectorLockFailure"
	errCodeEVCommunicationErrorStr = "EVCommunicationError"
	errCodeGroundFailureStr        = "GroundFailure"
	errCodeHighTemperatureStr      = "HighTemperature"
	errCodeInternalErrorStr        = "InternalError"
	errCodeLocalListConflictStr    = "LocalListConflict"
	errCodeOtherErrorStr           = "OtherError"
	errCodeOverCurrentFailureStr   = "OverCurrentFailure"
	errCodeOverVoltageStr          = "OverVoltage"
	errCodePowerMeterFailureStr    = "PowerMeterFailure"
	errCodePowerSwitchFailureStr   = "PowerSwitchFailure"
	errCodeReaderFailureStr        = "ReaderFailure"
	errCodeResetFailureStr         = "ResetFailure"
	errCodeUnderVoltageStr         = "UnderVoltage"
	errCodeWeakSignalStr           = "WeakSignal"
	errCodeMethodString            = "ChargePointErrorCode.String()"
)

func TestChargePointErrorCode_IsValid_NoError(t *testing.T) {
	t.Parallel()

	if !ChargePointErrorCodeNoError.IsValid() {
		t.Errorf(ErrorIsValidFalse, "ErrCodeNoError")
	}
}

func TestChargePointErrorCode_IsValid_ConnectorLockFailure(t *testing.T) {
	t.Parallel()

	if !ChargePointErrorCodeConnectorLockFailure.IsValid() {
		t.Errorf(ErrorIsValidFalse, "ErrCodeConnectorLockFailure")
	}
}

func TestChargePointErrorCode_IsValid_EVCommunicationError(t *testing.T) {
	t.Parallel()

	if !ChargePointErrorCodeEVCommunicationError.IsValid() {
		t.Errorf(ErrorIsValidFalse, "ErrCodeEVCommunicationError")
	}
}

func TestChargePointErrorCode_IsValid_GroundFailure(t *testing.T) {
	t.Parallel()

	if !ChargePointErrorCodeGroundFailure.IsValid() {
		t.Errorf(ErrorIsValidFalse, "ErrCodeGroundFailure")
	}
}

func TestChargePointErrorCode_IsValid_HighTemperature(t *testing.T) {
	t.Parallel()

	if !ChargePointErrorCodeHighTemperature.IsValid() {
		t.Errorf(ErrorIsValidFalse, "ErrCodeHighTemperature")
	}
}

func TestChargePointErrorCode_IsValid_InternalError(t *testing.T) {
	t.Parallel()

	if !ChargePointErrorCodeInternalError.IsValid() {
		t.Errorf(ErrorIsValidFalse, "ErrCodeInternalError")
	}
}

func TestChargePointErrorCode_IsValid_LocalListConflict(t *testing.T) {
	t.Parallel()

	if !ChargePointErrorCodeLocalListConflict.IsValid() {
		t.Errorf(ErrorIsValidFalse, "ErrCodeLocalListConflict")
	}
}

func TestChargePointErrorCode_IsValid_OtherError(t *testing.T) {
	t.Parallel()

	if !ChargePointErrorCodeOtherError.IsValid() {
		t.Errorf(ErrorIsValidFalse, "ErrCodeOtherError")
	}
}

func TestChargePointErrorCode_IsValid_OverCurrentFailure(t *testing.T) {
	t.Parallel()

	if !ChargePointErrorCodeOverCurrentFailure.IsValid() {
		t.Errorf(ErrorIsValidFalse, "ErrCodeOverCurrentFailure")
	}
}

func TestChargePointErrorCode_IsValid_OverVoltage(t *testing.T) {
	t.Parallel()

	if !ChargePointErrorCodeOverVoltage.IsValid() {
		t.Errorf(ErrorIsValidFalse, "ErrCodeOverVoltage")
	}
}

func TestChargePointErrorCode_IsValid_PowerMeterFailure(t *testing.T) {
	t.Parallel()

	if !ChargePointErrorCodePowerMeterFailure.IsValid() {
		t.Errorf(ErrorIsValidFalse, "ErrCodePowerMeterFailure")
	}
}

func TestChargePointErrorCode_IsValid_PowerSwitchFailure(t *testing.T) {
	t.Parallel()

	if !ChargePointErrorCodePowerSwitchFailure.IsValid() {
		t.Errorf(ErrorIsValidFalse, "ErrCodePowerSwitchFailure")
	}
}

func TestChargePointErrorCode_IsValid_ReaderFailure(t *testing.T) {
	t.Parallel()

	if !ChargePointErrorCodeReaderFailure.IsValid() {
		t.Errorf(ErrorIsValidFalse, "ErrCodeReaderFailure")
	}
}

func TestChargePointErrorCode_IsValid_ResetFailure(t *testing.T) {
	t.Parallel()

	if !ChargePointErrorCodeResetFailure.IsValid() {
		t.Errorf(ErrorIsValidFalse, "ErrCodeResetFailure")
	}
}

func TestChargePointErrorCode_IsValid_UnderVoltage(t *testing.T) {
	t.Parallel()

	if !ChargePointErrorCodeUnderVoltage.IsValid() {
		t.Errorf(ErrorIsValidFalse, "ErrCodeUnderVoltage")
	}
}

func TestChargePointErrorCode_IsValid_WeakSignal(t *testing.T) {
	t.Parallel()

	if !ChargePointErrorCodeWeakSignal.IsValid() {
		t.Errorf(ErrorIsValidFalse, "ErrCodeWeakSignal")
	}
}

func TestChargePointErrorCode_IsValid_Empty(t *testing.T) {
	t.Parallel()

	errCode := ChargePointErrorCode("")
	if errCode.IsValid() {
		t.Errorf(ErrorIsValidTrue, "ChargePointErrorCode(\"\")")
	}
}

func TestChargePointErrorCode_IsValid_Unknown(t *testing.T) {
	t.Parallel()

	errCode := ChargePointErrorCode("Unknown")
	if errCode.IsValid() {
		t.Errorf(ErrorIsValidTrue, "ChargePointErrorCode(\"Unknown\")")
	}
}

func TestChargePointErrorCode_IsValid_Lowercase(t *testing.T) {
	t.Parallel()

	errCode := ChargePointErrorCode("noerror")
	if errCode.IsValid() {
		t.Errorf(ErrorIsValidTrue, "ChargePointErrorCode(\"noerror\")")
	}
}

func TestChargePointErrorCode_String_NoError(t *testing.T) {
	t.Parallel()

	got := ChargePointErrorCodeNoError.String()
	if got != errCodeNoErrorStr {
		t.Errorf(
			ErrorMethodMismatch,
			errCodeMethodString,
			got,
			errCodeNoErrorStr,
		)
	}
}

func TestChargePointErrorCode_String_ConnectorLockFailure(t *testing.T) {
	t.Parallel()

	got := ChargePointErrorCodeConnectorLockFailure.String()
	if got != errCodeConnectorLockFailureStr {
		t.Errorf(
			ErrorMethodMismatch,
			errCodeMethodString,
			got,
			errCodeConnectorLockFailureStr,
		)
	}
}

func TestChargePointErrorCode_String_EVCommunicationError(t *testing.T) {
	t.Parallel()

	got := ChargePointErrorCodeEVCommunicationError.String()
	if got != errCodeEVCommunicationErrorStr {
		t.Errorf(
			ErrorMethodMismatch,
			errCodeMethodString,
			got,
			errCodeEVCommunicationErrorStr,
		)
	}
}

func TestChargePointErrorCode_String_GroundFailure(t *testing.T) {
	t.Parallel()

	got := ChargePointErrorCodeGroundFailure.String()
	if got != errCodeGroundFailureStr {
		t.Errorf(
			ErrorMethodMismatch,
			errCodeMethodString,
			got,
			errCodeGroundFailureStr,
		)
	}
}

func TestChargePointErrorCode_String_HighTemperature(t *testing.T) {
	t.Parallel()

	got := ChargePointErrorCodeHighTemperature.String()
	if got != errCodeHighTemperatureStr {
		t.Errorf(
			ErrorMethodMismatch,
			errCodeMethodString,
			got,
			errCodeHighTemperatureStr,
		)
	}
}

func TestChargePointErrorCode_String_InternalError(t *testing.T) {
	t.Parallel()

	got := ChargePointErrorCodeInternalError.String()
	if got != errCodeInternalErrorStr {
		t.Errorf(
			ErrorMethodMismatch,
			errCodeMethodString,
			got,
			errCodeInternalErrorStr,
		)
	}
}

func TestChargePointErrorCode_String_LocalListConflict(t *testing.T) {
	t.Parallel()

	got := ChargePointErrorCodeLocalListConflict.String()
	if got != errCodeLocalListConflictStr {
		t.Errorf(
			ErrorMethodMismatch,
			errCodeMethodString,
			got,
			errCodeLocalListConflictStr,
		)
	}
}

func TestChargePointErrorCode_String_OtherError(t *testing.T) {
	t.Parallel()

	got := ChargePointErrorCodeOtherError.String()
	if got != errCodeOtherErrorStr {
		t.Errorf(
			ErrorMethodMismatch,
			errCodeMethodString,
			got,
			errCodeOtherErrorStr,
		)
	}
}

func TestChargePointErrorCode_String_OverCurrentFailure(t *testing.T) {
	t.Parallel()

	got := ChargePointErrorCodeOverCurrentFailure.String()
	if got != errCodeOverCurrentFailureStr {
		t.Errorf(
			ErrorMethodMismatch,
			errCodeMethodString,
			got,
			errCodeOverCurrentFailureStr,
		)
	}
}

func TestChargePointErrorCode_String_OverVoltage(t *testing.T) {
	t.Parallel()

	got := ChargePointErrorCodeOverVoltage.String()
	if got != errCodeOverVoltageStr {
		t.Errorf(
			ErrorMethodMismatch,
			errCodeMethodString,
			got,
			errCodeOverVoltageStr,
		)
	}
}

func TestChargePointErrorCode_String_PowerMeterFailure(t *testing.T) {
	t.Parallel()

	got := ChargePointErrorCodePowerMeterFailure.String()
	if got != errCodePowerMeterFailureStr {
		t.Errorf(
			ErrorMethodMismatch,
			errCodeMethodString,
			got,
			errCodePowerMeterFailureStr,
		)
	}
}

func TestChargePointErrorCode_String_PowerSwitchFailure(t *testing.T) {
	t.Parallel()

	got := ChargePointErrorCodePowerSwitchFailure.String()
	if got != errCodePowerSwitchFailureStr {
		t.Errorf(
			ErrorMethodMismatch,
			errCodeMethodString,
			got,
			errCodePowerSwitchFailureStr,
		)
	}
}

func TestChargePointErrorCode_String_ReaderFailure(t *testing.T) {
	t.Parallel()

	got := ChargePointErrorCodeReaderFailure.String()
	if got != errCodeReaderFailureStr {
		t.Errorf(
			ErrorMethodMismatch,
			errCodeMethodString,
			got,
			errCodeReaderFailureStr,
		)
	}
}

func TestChargePointErrorCode_String_ResetFailure(t *testing.T) {
	t.Parallel()

	got := ChargePointErrorCodeResetFailure.String()
	if got != errCodeResetFailureStr {
		t.Errorf(
			ErrorMethodMismatch,
			errCodeMethodString,
			got,
			errCodeResetFailureStr,
		)
	}
}

func TestChargePointErrorCode_String_UnderVoltage(t *testing.T) {
	t.Parallel()

	got := ChargePointErrorCodeUnderVoltage.String()
	if got != errCodeUnderVoltageStr {
		t.Errorf(
			ErrorMethodMismatch,
			errCodeMethodString,
			got,
			errCodeUnderVoltageStr,
		)
	}
}

func TestChargePointErrorCode_String_WeakSignal(t *testing.T) {
	t.Parallel()

	got := ChargePointErrorCodeWeakSignal.String()
	if got != errCodeWeakSignalStr {
		t.Errorf(
			ErrorMethodMismatch,
			errCodeMethodString,
			got,
			errCodeWeakSignalStr,
		)
	}
}
