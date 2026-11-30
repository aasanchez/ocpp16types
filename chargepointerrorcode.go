package ocpp16types //nolint:dupl // Every enumeration file has the same layout.

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ChargePointErrorCode("")

// ChargePointErrorCode is the OCPP 1.6 enumeration ChargePointErrorCode:
// "Charge Point status reported in StatusNotification.req."
//
// ChargePointErrorCode is the errorCode field of StatusNotification.req:
// "This contains the error code reported by the Charge Point." The status
// field of the same message is a [ChargePointStatus] (section 7.7). The
// spec text above is quoted as written in section 7.6.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.6 ChargePointErrorCode.
type ChargePointErrorCode string

// [ChargePointErrorCode] values, as defined in OCPP 1.6 Edition 2, section 7.6.
const (
	// ChargePointErrorCodeConnectorLockFailure is
	// "ConnectorLockFailure": "Failure to lock or unlock connector."
	ChargePointErrorCodeConnectorLockFailure ChargePointErrorCode = "ConnectorLockFailure"
	// ChargePointErrorCodeEVCommunicationError is
	// "EVCommunicationError": "Communication failure with the vehicle,
	// might be Mode 3 or other communication protocol problem. This is
	// not a real error in the sense that the Charge Point doesn't need
	// to go to the faulted state. Instead, it should go to the
	// SuspendedEVSE state."
	ChargePointErrorCodeEVCommunicationError ChargePointErrorCode = "EVCommunicationError"
	// ChargePointErrorCodeGroundFailure is "GroundFailure": "Ground
	// fault circuit interrupter has been activated."
	ChargePointErrorCodeGroundFailure ChargePointErrorCode = "GroundFailure"
	// ChargePointErrorCodeHighTemperature is "HighTemperature":
	// "Temperature inside Charge Point is too high."
	ChargePointErrorCodeHighTemperature ChargePointErrorCode = "HighTemperature"
	// ChargePointErrorCodeInternalError is "InternalError": "Error in
	// internal hard- or software component."
	ChargePointErrorCodeInternalError ChargePointErrorCode = "InternalError"
	// ChargePointErrorCodeLocalListConflict is "LocalListConflict": "The
	// authorization information received from the Central System is in
	// conflict with the LocalAuthorizationList."
	ChargePointErrorCodeLocalListConflict ChargePointErrorCode = "LocalListConflict"
	// ChargePointErrorCodeNoError is "NoError": "No error to report."
	ChargePointErrorCodeNoError ChargePointErrorCode = "NoError"
	// ChargePointErrorCodeOtherError is "OtherError": "Other type of
	// error. More information in vendorErrorCode."
	ChargePointErrorCodeOtherError ChargePointErrorCode = "OtherError"
	// ChargePointErrorCodeOverCurrentFailure is "OverCurrentFailure":
	// "Over current protection device has tripped."
	ChargePointErrorCodeOverCurrentFailure ChargePointErrorCode = "OverCurrentFailure"
	// ChargePointErrorCodeOverVoltage is "OverVoltage": "Voltage has
	// risen above an acceptable level."
	ChargePointErrorCodeOverVoltage ChargePointErrorCode = "OverVoltage"
	// ChargePointErrorCodePowerMeterFailure is "PowerMeterFailure":
	// "Failure to read electrical/energy/power meter."
	ChargePointErrorCodePowerMeterFailure ChargePointErrorCode = "PowerMeterFailure"
	// ChargePointErrorCodePowerSwitchFailure is "PowerSwitchFailure":
	// "Failure to control power switch."
	ChargePointErrorCodePowerSwitchFailure ChargePointErrorCode = "PowerSwitchFailure"
	// ChargePointErrorCodeReaderFailure is "ReaderFailure": "Failure
	// with idTag reader."
	ChargePointErrorCodeReaderFailure ChargePointErrorCode = "ReaderFailure"
	// ChargePointErrorCodeResetFailure is "ResetFailure": "Unable to
	// perform a reset."
	ChargePointErrorCodeResetFailure ChargePointErrorCode = "ResetFailure"
	// ChargePointErrorCodeUnderVoltage is "UnderVoltage": "Voltage has
	// dropped below an acceptable level."
	ChargePointErrorCodeUnderVoltage ChargePointErrorCode = "UnderVoltage"
	// ChargePointErrorCodeWeakSignal is "WeakSignal": "Wireless
	// communication device reports a weak signal."
	ChargePointErrorCodeWeakSignal ChargePointErrorCode = "WeakSignal"
)

// IsValid reports whether the value is one of the [ChargePointErrorCode] values
// in OCPP 1.6 Edition 2, section 7.6.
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

// String returns the value as written in the spec.
func (c ChargePointErrorCode) String() string {
	return string(c)
}

// ParseChargePointErrorCode returns the [ChargePointErrorCode] whose value is
// exactly input, as spelled in OCPP 1.6 Edition 2, section 7.6. The match is
// case-sensitive and input is not trimmed. For example,
// ParseChargePointErrorCode("ConnectorLockFailure") returns
// ChargePointErrorCodeConnectorLockFailure, but
// ParseChargePointErrorCode("connectorlockfailure") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ChargePointErrorCode values of section 7.6.
func ParseChargePointErrorCode(input string) (ChargePointErrorCode, error) {
	return parseEnum[ChargePointErrorCode](input, "ChargePointErrorCode", "7.6")
}
