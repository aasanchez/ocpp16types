package ocpp16types

import (
	"errors"
	"go/ast"
	"slices"
	"strings"
	"testing"
	"unicode"
)

const (
	// testSpace is a single space, which no enumeration value holds.
	testSpace = " "
	// testNotAnEnumValue is text that is not a value of any enumeration.
	testNotAnEnumValue = "NotAnOcppValue"
)

// parseEnumCase lists one enumeration type, its section in OCPP 1.6
// Edition 2 and every value that section defines. The values are written as
// literals copied from the spec, so a wrong constant in the package makes
// the test fail.
type parseEnumCase struct {
	typeName string
	section  string
	parse    func(string) (string, error)
	values   []string
}

// parseFunc adapts a Parse<Enum> function to a function that returns the
// parsed value as a plain string, so one table can hold every enumeration.
func parseFunc[T ~string](
	parse func(string) (T, error),
) func(string) (string, error) {
	return func(input string) (string, error) {
		value, err := parse(input)

		return string(value), err
	}
}

// parseEnumCases returns one parseEnumCase for each enumeration type of
// chapter 7.
//
//nolint:funlen,goconst,maintidx,revive // Literals copied from the spec.
func parseEnumCases() []parseEnumCase {
	return []parseEnumCase{
		{
			typeName: "AuthorizationStatus",
			section:  "7.2",
			parse:    parseFunc(ParseAuthorizationStatus),
			values: []string{
				"Accepted",
				"Blocked",
				"Expired",
				"Invalid",
				"ConcurrentTx",
			},
		},
		{
			typeName: "AvailabilityStatus",
			section:  "7.3",
			parse:    parseFunc(ParseAvailabilityStatus),
			values: []string{
				"Accepted",
				"Rejected",
				"Scheduled",
			},
		},
		{
			typeName: "AvailabilityType",
			section:  "7.4",
			parse:    parseFunc(ParseAvailabilityType),
			values: []string{
				"Inoperative",
				"Operative",
			},
		},
		{
			typeName: "CancelReservationStatus",
			section:  "7.5",
			parse:    parseFunc(ParseCancelReservationStatus),
			values: []string{
				"Accepted",
				"Rejected",
			},
		},
		{
			typeName: "ChargePointErrorCode",
			section:  "7.6",
			parse:    parseFunc(ParseChargePointErrorCode),
			values: []string{
				"ConnectorLockFailure",
				"EVCommunicationError",
				"GroundFailure",
				"HighTemperature",
				"InternalError",
				"LocalListConflict",
				"NoError",
				"OtherError",
				"OverCurrentFailure",
				"OverVoltage",
				"PowerMeterFailure",
				"PowerSwitchFailure",
				"ReaderFailure",
				"ResetFailure",
				"UnderVoltage",
				"WeakSignal",
			},
		},
		{
			typeName: "ChargePointStatus",
			section:  "7.7",
			parse:    parseFunc(ParseChargePointStatus),
			values: []string{
				"Available",
				"Preparing",
				"Charging",
				"SuspendedEV",
				"SuspendedEVSE",
				"Finishing",
				"Reserved",
				"Unavailable",
				"Faulted",
			},
		},
		{
			typeName: "ChargingProfileKindType",
			section:  "7.9",
			parse:    parseFunc(ParseChargingProfileKindType),
			values: []string{
				"Absolute",
				"Recurring",
				"Relative",
			},
		},
		{
			typeName: "ChargingProfilePurposeType",
			section:  "7.10",
			parse:    parseFunc(ParseChargingProfilePurposeType),
			values: []string{
				"ChargePointMaxProfile",
				"TxDefaultProfile",
				"TxProfile",
			},
		},
		{
			typeName: "ChargingProfileStatus",
			section:  "7.11",
			parse:    parseFunc(ParseChargingProfileStatus),
			values: []string{
				"Accepted",
				"Rejected",
				"NotSupported",
			},
		},
		{
			typeName: "ChargingRateUnitType",
			section:  "7.12",
			parse:    parseFunc(ParseChargingRateUnitType),
			values: []string{
				"W",
				"A",
			},
		},
		{
			typeName: "ClearCacheStatus",
			section:  "7.20",
			parse:    parseFunc(ParseClearCacheStatus),
			values: []string{
				"Accepted",
				"Rejected",
			},
		},
		{
			typeName: "ClearChargingProfileStatus",
			section:  "7.21",
			parse:    parseFunc(ParseClearChargingProfileStatus),
			values: []string{
				"Accepted",
				"Unknown",
			},
		},
		{
			typeName: "ConfigurationStatus",
			section:  "7.22",
			parse:    parseFunc(ParseConfigurationStatus),
			values: []string{
				"Accepted",
				"Rejected",
				"RebootRequired",
				"NotSupported",
			},
		},
		{
			typeName: "DataTransferStatus",
			section:  "7.23",
			parse:    parseFunc(ParseDataTransferStatus),
			values: []string{
				"Accepted",
				"Rejected",
				"UnknownMessageId",
				"UnknownVendorId",
			},
		},
		{
			typeName: "DiagnosticsStatus",
			section:  "7.24",
			parse:    parseFunc(ParseDiagnosticsStatus),
			values: []string{
				"Idle",
				"Uploaded",
				"UploadFailed",
				"Uploading",
			},
		},
		{
			typeName: "FirmwareStatus",
			section:  "7.25",
			parse:    parseFunc(ParseFirmwareStatus),
			values: []string{
				"Downloaded",
				"DownloadFailed",
				"Downloading",
				"Idle",
				"InstallationFailed",
				"Installing",
				"Installed",
			},
		},
		{
			typeName: "GetCompositeScheduleStatus",
			section:  "7.26",
			parse:    parseFunc(ParseGetCompositeScheduleStatus),
			values: []string{
				"Accepted",
				"Rejected",
			},
		},
		{
			typeName: "Location",
			section:  "7.30",
			parse:    parseFunc(ParseLocation),
			values: []string{
				"Body",
				"Cable",
				"EV",
				"Inlet",
				"Outlet",
			},
		},
		{
			typeName: "Measurand",
			section:  "7.31",
			parse:    parseFunc(ParseMeasurand),
			values: []string{
				"Current.Export",
				"Current.Import",
				"Current.Offered",
				"Energy.Active.Export.Register",
				"Energy.Active.Import.Register",
				"Energy.Reactive.Export.Register",
				"Energy.Reactive.Import.Register",
				"Energy.Active.Export.Interval",
				"Energy.Active.Import.Interval",
				"Energy.Reactive.Export.Interval",
				"Energy.Reactive.Import.Interval",
				"Frequency",
				"Power.Active.Export",
				"Power.Active.Import",
				"Power.Factor",
				"Power.Offered",
				"Power.Reactive.Export",
				"Power.Reactive.Import",
				"RPM",
				"SoC",
				"Temperature",
				"Voltage",
			},
		},
		{
			typeName: "MessageTrigger",
			section:  "7.32",
			parse:    parseFunc(ParseMessageTrigger),
			values: []string{
				"BootNotification",
				"DiagnosticsStatusNotification",
				"FirmwareStatusNotification",
				"Heartbeat",
				"MeterValues",
				"StatusNotification",
			},
		},
		{
			typeName: "Phase",
			section:  "7.34",
			parse:    parseFunc(ParsePhase),
			values: []string{
				"L1",
				"L2",
				"L3",
				"N",
				"L1-N",
				"L2-N",
				"L3-N",
				"L1-L2",
				"L2-L3",
				"L3-L1",
			},
		},
		{
			typeName: "ReadingContext",
			section:  "7.35",
			parse:    parseFunc(ParseReadingContext),
			values: []string{
				"Interruption.Begin",
				"Interruption.End",
				"Other",
				"Sample.Clock",
				"Sample.Periodic",
				"Transaction.Begin",
				"Transaction.End",
				"Trigger",
			},
		},
		{
			typeName: "Reason",
			section:  "7.36",
			parse:    parseFunc(ParseReason),
			values: []string{
				"DeAuthorized",
				"EmergencyStop",
				"EVDisconnected",
				"HardReset",
				"Local",
				"Other",
				"PowerLoss",
				"Reboot",
				"Remote",
				"SoftReset",
				"UnlockCommand",
			},
		},
		{
			typeName: "RecurrencyKindType",
			section:  "7.37",
			parse:    parseFunc(ParseRecurrencyKindType),
			values: []string{
				"Daily",
				"Weekly",
			},
		},
		{
			typeName: "RegistrationStatus",
			section:  "7.38",
			parse:    parseFunc(ParseRegistrationStatus),
			values: []string{
				"Accepted",
				"Pending",
				"Rejected",
			},
		},
		{
			typeName: "RemoteStartStopStatus",
			section:  "7.39",
			parse:    parseFunc(ParseRemoteStartStopStatus),
			values: []string{
				"Accepted",
				"Rejected",
			},
		},
		{
			typeName: "ReservationStatus",
			section:  "7.40",
			parse:    parseFunc(ParseReservationStatus),
			values: []string{
				"Accepted",
				"Faulted",
				"Occupied",
				"Rejected",
				"Unavailable",
			},
		},
		{
			typeName: "ResetStatus",
			section:  "7.41",
			parse:    parseFunc(ParseResetStatus),
			values: []string{
				"Accepted",
				"Rejected",
			},
		},
		{
			typeName: "ResetType",
			section:  "7.42",
			parse:    parseFunc(ParseResetType),
			values: []string{
				"Hard",
				"Soft",
			},
		},
		{
			typeName: "TriggerMessageStatus",
			section:  "7.44",
			parse:    parseFunc(ParseTriggerMessageStatus),
			values: []string{
				"Accepted",
				"Rejected",
				"NotImplemented",
			},
		},
		{
			typeName: "UnitOfMeasure",
			section:  "7.45",
			parse:    parseFunc(ParseUnitOfMeasure),
			values: []string{
				"Wh",
				"kWh",
				"varh",
				"kvarh",
				"W",
				"kW",
				"VA",
				"kVA",
				"var",
				"kvar",
				"A",
				"V",
				"Celsius",
				"Fahrenheit",
				"K",
				"Percent",
			},
		},
		{
			typeName: "UnlockStatus",
			section:  "7.46",
			parse:    parseFunc(ParseUnlockStatus),
			values: []string{
				"Unlocked",
				"UnlockFailed",
				"NotSupported",
			},
		},
		{
			typeName: "UpdateStatus",
			section:  "7.47",
			parse:    parseFunc(ParseUpdateStatus),
			values: []string{
				"Accepted",
				"Failed",
				"NotSupported",
				"VersionMismatch",
			},
		},
		{
			typeName: "UpdateType",
			section:  "7.48",
			parse:    parseFunc(ParseUpdateType),
			values: []string{
				"Full",
				"Differential",
			},
		},
		{
			typeName: "ValueFormat",
			section:  "7.49",
			parse:    parseFunc(ParseValueFormat),
			values: []string{
				"Raw",
				"SignedData",
			},
		},
	}
}

func TestParseEnum_AcceptsEverySpecValue(t *testing.T) {
	t.Parallel()

	for _, test := range allParseEnumCases() {
		for _, value := range test.values {
			checkParseAccepts(t, test, value)
		}
	}
}

// checkParseAccepts fails the test unless the Parse function of test
// returns value unchanged and no error.
func checkParseAccepts(t *testing.T, test parseEnumCase, value string) {
	t.Helper()

	got, err := test.parse(value)
	if err != nil {
		t.Errorf("Parse%s(%q) error = %v, want nil",
			test.typeName, value, err)

		return
	}

	if got != value {
		t.Errorf("Parse%s(%q) = %q, want %q",
			test.typeName, value, got, value)
	}
}

// invalidEnumInputs returns inputs that Parse<Enum> must reject for a type
// whose first spec value is first with ErrInvalidValue. They show that the
// match is exact: no case folding and no trimming. The empty input wraps
// ErrEmptyValue instead (see TestParseEnum_RejectsEmptyInput). An input
// that is by chance another spec value of the same type is skipped by the
// caller.
func invalidEnumInputs(first string) []string {
	return []string{
		testSpace,
		testNotAnEnumValue,
		testSpace + first,
		first + " ",
		first + "\n",
		strings.ToLower(first),
		strings.ToUpper(first),
	}
}

func TestParseEnum_RejectsInexactInput(t *testing.T) {
	t.Parallel()

	for _, test := range allParseEnumCases() {
		for _, input := range invalidEnumInputs(test.values[firstIndex]) {
			if !slices.Contains(test.values, input) {
				checkParseRejects(t, test, input)
			}
		}
	}
}

// checkParseRejects fails the test unless the Parse function of test
// rejects input with the zero value and ErrInvalidValue.
func checkParseRejects(t *testing.T, test parseEnumCase, input string) {
	t.Helper()

	got, err := test.parse(input)
	if err == nil {
		t.Errorf(ErrorWantNil, parseName(test.typeName)+"("+input+")")

		return
	}

	if got != "" {
		t.Errorf("Parse%s(%q) = %q, want zero value on error",
			test.typeName, input, got)
	}

	if !errors.Is(err, ErrInvalidValue) {
		t.Errorf("Parse%s(%q) error = %v, want ErrInvalidValue",
			test.typeName, input, err)
	}
}

func TestParseEnum_RejectsEmptyInput(t *testing.T) {
	t.Parallel()

	for _, test := range allParseEnumCases() {
		got, err := test.parse("")
		if err == nil {
			t.Errorf(ErrorWantNil, parseName(test.typeName)+"(\"\")")

			continue
		}

		if got != "" {
			t.Errorf("Parse%s(\"\") = %q, want zero value on error",
				test.typeName, got)
		}

		if errors.Is(err, ErrInvalidValue) {
			t.Errorf("Parse%s(\"\") error = %v, want no ErrInvalidValue",
				test.typeName, err)
		}

		requireValidationError(t, err, ValidationError{
			Field: "",
			Type:  test.typeName,
			Value: "",
			Rule: "the empty string is not a value of the " + test.typeName +
				" enumeration",
			Section: test.section,
			Err:     ErrEmptyValue,
		})
	}
}

func TestParseEnum_ErrorNamesTypeAndSection(t *testing.T) {
	t.Parallel()

	for _, test := range allParseEnumCases() {
		_, err := test.parse(testNotAnEnumValue)
		if err == nil {
			t.Errorf(ErrorWantNil, parseName(test.typeName)+
				"(\""+testNotAnEnumValue+"\")")

			continue
		}

		requireValidationError(t, err, ValidationError{
			Field:   "",
			Type:    test.typeName,
			Value:   testNotAnEnumValue,
			Rule:    "not a value of the " + test.typeName + " enumeration",
			Section: test.section,
			Err:     ErrInvalidValue,
		})
	}
}

// allParseEnumCases returns the cases of every enumeration of the
// package: chapter 7 and section 6 of the Security Whitepaper.
func allParseEnumCases() []parseEnumCase {
	return append(parseEnumCases(), securityParseEnumCases()...)
}

// parseName returns the name of the Parse function of the enumeration
// typeName, for example "ParseAuthorizationStatus".
func parseName(typeName string) string {
	return "Parse" + typeName
}

// TestParseEnum_ConstantNamesMatchValues checks that the name of every
// enumeration constant is its type name followed by its value, with each
// word of the value capitalised and other characters left out, for example
// FirmwareStatusIdle = "Idle" and MeasurandEnergyActiveExportRegister =
// "Energy.Active.Export.Register". The Parse tests use the spec values as
// literals, so only this test catches two constants with swapped values.
func TestParseEnum_ConstantNamesMatchValues(t *testing.T) {
	t.Parallel()

	for _, valueSpec := range constSpecs(parsePackageFiles(t)) {
		if isEnumerationValue(valueSpec) {
			checkConstantName(t, valueSpec)
		}
	}
}

// checkConstantName fails the test unless each name of valueSpec is its
// type name followed by constantSuffix of its value.
func checkConstantName(t *testing.T, valueSpec *ast.ValueSpec) {
	t.Helper()

	typeName, ok := valueSpec.Type.(*ast.Ident)
	if !ok {
		t.Fatalf("%s: type is not a plain name", valueSpec.Names[firstIndex])
	}

	value := stringLiteral(valueSpec.Values[firstIndex])
	want := typeName.Name + constantSuffix(value)

	for _, name := range valueSpec.Names {
		if name.Name != want {
			t.Errorf("%s = %q, want the name %s", name.Name, value, want)
		}
	}
}

// constantSuffix returns value with the first letter of each word in upper
// case and every character that is not a letter or a digit left out.
func constantSuffix(value string) string {
	var suffix strings.Builder

	wordStart := true

	for _, char := range value {
		if !unicode.IsLetter(char) && !unicode.IsDigit(char) {
			wordStart = true

			continue
		}

		if wordStart {
			char = unicode.ToUpper(char)
			wordStart = false
		}

		_, _ = suffix.WriteRune(char)
	}

	return suffix.String()
}
