package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ChargePointErrorCode("")

// ChargePointErrorCode represents the error code reported in a
// StatusNotification as defined in OCPP 1.6.
type ChargePointErrorCode string

// ChargePointErrorCode enumeration values as defined in OCPP 1.6.
const (
	ChargePointErrorCodeConnectorLockFailure ChargePointErrorCode = "ConnectorLockFailure"
	ChargePointErrorCodeEVCommunicationError ChargePointErrorCode = "EVCommunicationError"
	ChargePointErrorCodeGroundFailure        ChargePointErrorCode = "GroundFailure"
	ChargePointErrorCodeHighTemperature      ChargePointErrorCode = "HighTemperature"
	ChargePointErrorCodeInternalError        ChargePointErrorCode = "InternalError"
	ChargePointErrorCodeLocalListConflict    ChargePointErrorCode = "LocalListConflict"
	ChargePointErrorCodeNoError              ChargePointErrorCode = "NoError"
	ChargePointErrorCodeOtherError           ChargePointErrorCode = "OtherError"
	ChargePointErrorCodeOverCurrentFailure   ChargePointErrorCode = "OverCurrentFailure"
	ChargePointErrorCodeOverVoltage          ChargePointErrorCode = "OverVoltage"
	ChargePointErrorCodePowerMeterFailure    ChargePointErrorCode = "PowerMeterFailure"
	ChargePointErrorCodePowerSwitchFailure   ChargePointErrorCode = "PowerSwitchFailure"
	ChargePointErrorCodeReaderFailure        ChargePointErrorCode = "ReaderFailure"
	ChargePointErrorCodeResetFailure         ChargePointErrorCode = "ResetFailure"
	ChargePointErrorCodeUnderVoltage         ChargePointErrorCode = "UnderVoltage"
	ChargePointErrorCodeWeakSignal           ChargePointErrorCode = "WeakSignal"
)

// IsValid checks if the ChargePointErrorCode value is valid per OCPP 1.6.
func (c ChargePointErrorCode) IsValid() bool {
	switch c {
	case ChargePointErrorCodeConnectorLockFailure,
		ChargePointErrorCodeEVCommunicationError,
		ChargePointErrorCodeGroundFailure,
		ChargePointErrorCodeHighTemperature,
		ChargePointErrorCodeInternalError,
		ChargePointErrorCodeLocalListConflict,
		ChargePointErrorCodeNoError,
		ChargePointErrorCodeOtherError,
		ChargePointErrorCodeOverCurrentFailure,
		ChargePointErrorCodeOverVoltage,
		ChargePointErrorCodePowerMeterFailure,
		ChargePointErrorCodePowerSwitchFailure,
		ChargePointErrorCodeReaderFailure,
		ChargePointErrorCodeResetFailure,
		ChargePointErrorCodeUnderVoltage,
		ChargePointErrorCodeWeakSignal:
		return true
	default:
		return false
	}
}

// String returns the string representation of ChargePointErrorCode.
func (c ChargePointErrorCode) String() string {
	return string(c)
}

// ParseChargePointErrorCode returns the ChargePointErrorCode whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.6. The match is case-sensitive and
// input is not trimmed. For example, ParseChargePointErrorCode("ConnectorLockFailure") returns
// ChargePointErrorCodeConnectorLockFailure, but ParseChargePointErrorCode("connectorlockfailure") returns an error.
//
// ParseChargePointErrorCode returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the ChargePointErrorCode values. This includes an empty input.
func ParseChargePointErrorCode(input string) (ChargePointErrorCode, error) {
	return parseEnum[ChargePointErrorCode](input, "ChargePointErrorCode", "7.6")
}
