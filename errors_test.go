//go:build !functional && !integration

package ocpp16types

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

const (
	// testRule is a Rule that the tests use.
	testRule = "rule"
	// testShortText is a one-letter field, value or rule.
	testShortText = "x"
	// testDigitOne is the text "1", a value and a leading digit.
	testDigitOne = "1"
	// testMebibyte is the length of a very long input.
	testMebibyte = 1 << 20
	// maxErrorTextLength is the longest error text that the tests allow
	// for a very long input.
	maxErrorTextLength = 200
)

// errOther is an error that is not a *ValidationError.
var errOther = errors.New("other")

// validationErrorCase is one ValidationError and the text that Error must
// return for it.
type validationErrorCase struct {
	name string
	err  ValidationError
	want string
}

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

	cases := append(validationErrorCases(), securityValidationErrorCases()...)

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if got := test.err.Error(); got != test.want {
				t.Errorf(ErrorMethodMismatch, "Error()", got, test.want)
			}
		})
	}
}

// validationErrorCases returns the cases of TestValidationError_Error.
//
//nolint:funlen // A table of test cases.
func validationErrorCases() []validationErrorCase {
	return []validationErrorCase{
		{
			name: "all parts",
			err: ValidationError{
				Field:   fieldLimit,
				Type:    decimalType,
				Value:   "8.15",
				Rule:    "Accepts at most one digit fraction (e.g. 8.1)",
				Section: sectionChargingSchedulePeriod,
				Err:     ErrInvalidValue,
			},
			want: `limit: invalid value (4 bytes): accepts at most one digit ` +
				`fraction (e.g. 8.1) (decimal, OCPP 1.6 section 7.14)`,
		},
		{
			name: "empty value leaves out the value",
			err: ValidationError{
				Field:   fieldSampledValue,
				Type:    typeSampledValue,
				Value:   "",
				Rule:    "Required. One or more measured values",
				Section: sectionMeterValue,
				Err:     ErrEmptyValue,
			},
			want: "sampledValue: value cannot be empty: one or " +
				"more measured values (SampledValue, OCPP 1.6 section 7.33)",
		},
		{
			name: "no field and no section",
			err: ValidationError{
				Field:   "",
				Type:    integerType,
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
				Field:   testShortText,
				Type:    "",
				Value:   "y",
				Rule:    "",
				Section: chargingProfileSection,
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
				Field: "idTag",
				Type:  "CiString20Type",
				Value: "04A1B2C3D4E5F6A7B8C9D0",
				Rule: "A case insensitive string with a maximum length of " +
					"20 characters. [errata v4.0 item 3.58]",
				Section: sectionCiString20,
				Err:     ErrInvalidValue,
			},
			want: "idTag: invalid value (22 bytes): a case insensitive " +
				"string with a maximum length of 20 characters. [errata " +
				"v4.0 item 3.58] (CiString20Type, OCPP 1.6 section 7.15)",
		},
	}
}

// securityValidationErrorCases returns the cases of
// TestValidationError_Error with a Section of the Security Whitepaper.
func securityValidationErrorCases() []validationErrorCase {
	return []validationErrorCase{
		{
			name: "Security Whitepaper section",
			err: ValidationError{
				Field:   fieldLocation,
				Type:    ruleString512,
				Value:   "",
				Rule:    "Required. URI defining the origin of the firmware.",
				Section: "Security 6.9",
				Err:     ErrEmptyValue,
			},
			want: "location: value cannot be empty: URI defining the " +
				"origin of the firmware (string[0..512], OCPP 1.6 " +
				"Security section 6.9)",
		},
		{
			name: "Security Whitepaper section without type",
			err: ValidationError{
				Field:   "",
				Type:    "",
				Value:   "x",
				Rule:    "",
				Section: "Security 6.5",
				Err:     ErrInvalidValue,
			},
			want: "invalid value (1 byte) (OCPP 1.6 Security section 6.5)",
		},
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

func TestValidationErrors_TypedNil(t *testing.T) {
	t.Parallel()

	var typedNil *ValidationError

	for name, err := range map[string]error{
		"typed nil":         typedNil,
		"joined typed nil":  errors.Join(typedNil, errOther),
		"wrapped typed nil": fmt.Errorf("wrapped: %w", typedNil),
	} {
		if got := ValidationErrors(err); got != nil {
			t.Errorf("%s: ValidationErrors() = %v, want nil", name, got)
		}
	}
}

func TestValidationErrors_NoValidationError(t *testing.T) {
	t.Parallel()

	if got := ValidationErrors(ErrInvalidValue); got != nil {
		t.Errorf(
			ErrorMethodMismatch,
			"ValidationErrors(ErrInvalidValue)",
			got,
			nil,
		)
	}
}

func TestValidationErrors_JoinedAndWrapped(t *testing.T) {
	t.Parallel()

	first := invalidValue(
		"a", integerType, testDigitOne, testRule, chargingProfileSection,
	)
	second := emptyValue("b", typeSampledValue, testRule, sectionMeterValue)
	err := fmt.Errorf(
		"context: %w",
		errors.Join(first, second, ErrInvalidValue),
	)

	got := ValidationErrors(err)
	if len(got) != twoItems || got[firstIndex] != first ||
		got[secondIndex] != second {
		t.Errorf(
			ErrorMethodMismatch,
			"ValidationErrors",
			got,
			[]*ValidationError{first, second},
		)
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
		{name: "empty field", field: fieldLimit, inner: "", want: fieldLimit},
		{
			name:  "nested field",
			field: "chargingSchedule",
			inner: "duration",
			want:  "chargingSchedule.duration",
		},
		{
			name:  "index",
			field: fieldChargingSchedulePeriod,
			inner: "[0].limit",
			want:  "chargingSchedulePeriod[0].limit",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			checkInField(t, test.field, test.inner, test.want)
		})
	}
}

// checkInField checks that inField adds field to the inner Field path and
// returns the same error.
func checkInField(t *testing.T, field, inner, want string) {
	t.Helper()

	validationErr := invalidValue(
		inner, integerType, testDigitOne, testRule, chargingProfileSection,
	)

	err := inField(field, validationErr)
	if !errors.Is(err, validationErr) {
		t.Fatalf("inField returned %v, want the same error", err)
	}

	if validationErr.Field != want {
		t.Errorf(ErrorMethodMismatch, "Field", validationErr.Field, want)
	}
}

func TestInField_Nil(t *testing.T) {
	t.Parallel()

	err := inField(fieldLimit, nil)
	if err != nil {
		t.Errorf(ErrorMethodMismatch, "inField(nil)", err, nil)
	}
}

func TestValidationError_ErrorTextHasNoLongValue(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("A", testMebibyte)

	_, err := NewCiString20Type(long)
	if err == nil {
		t.Fatalf(ErrorWantNonNil, "NewCiString20Type")
	}

	if len(err.Error()) > maxErrorTextLength {
		t.Errorf("len(Error()) = %d, want at most %d",
			len(err.Error()), maxErrorTextLength)
	}

	if !strings.Contains(err.Error(), "(1048576 bytes)") {
		t.Errorf("Error() = %q, want the byte count", err.Error())
	}

	if got := ValidationErrors(err)[firstIndex].Value; got != long {
		t.Errorf("Value has %d bytes, want %d", len(got), len(long))
	}
}

// assertFields checks that err holds one *ValidationError for each field in
// want, in order.
func assertFields(t *testing.T, err error, want []string) {
	t.Helper()

	got := ValidationErrors(err)
	if len(got) != len(want) {
		t.Fatalf(
			"ValidationErrors(%v) has %d errors, want %d",
			err,
			len(got),
			len(want),
		)
	}

	for i, field := range want {
		if got[i].Field != field {
			t.Errorf(
				"ValidationErrors[%d].Field = %q, want %q",
				i,
				got[i].Field,
				field,
			)
		}
	}
}

func TestErrorRule(t *testing.T) {
	t.Parallel()

	cases := []struct {
		rule string
		want string
	}{
		{"", ""},
		{
			"Required. The unit of measure Limit is expressed in.",
			"the unit of measure Limit is expressed in",
		},
		{"Optional. Raw or signed data.", "raw or signed data"},
		{"Only printable ASCII allowed", "only printable ASCII allowed"},
		{"A value", "a value"},
		{"RFC 3339 date-time", "RFC 3339 date-time"},
		{"SHALL be 0.", "SHALL be 0"},
		{testShortText, testShortText},
		{"already lower case", "already lower case"},
	}

	for _, test := range cases {
		if got := errorRule(test.rule); got != test.want {
			t.Errorf("errorRule(%q) = %q, want %q", test.rule, got, test.want)
		}
	}
}

// checkPackageLimit fails the test unless err holds one [*ValidationError]
// that wraps ErrInvalidValue, has no Section and has a Rule that starts
// with "package limit: ", the form that the ErrInvalidValue godoc states.
func checkPackageLimit(t *testing.T, name string, err error) {
	t.Helper()

	errs := ValidationErrors(err)
	if len(errs) != oneItem {
		t.Fatalf(
			"%s: got %d validation errors, want 1: %v",
			name,
			len(errs),
			err,
		)
	}

	if !errors.Is(errs[firstIndex], ErrInvalidValue) {
		t.Errorf(
			"%s: error = %v, want %v",
			name,
			errs[firstIndex],
			ErrInvalidValue,
		)
	}

	if errs[firstIndex].Section != "" {
		t.Errorf("%s: Section = %q, want empty", name, errs[firstIndex].Section)
	}

	if !strings.HasPrefix(errs[firstIndex].Rule, "package limit: ") {
		t.Errorf(
			"%s: Rule = %q, want the prefix %q",
			name,
			errs[firstIndex].Rule,
			"package limit: ",
		)
	}
}

func TestValidationError_PackageLimits(t *testing.T) {
	t.Parallel()

	_, err := NewDateTime("2016-12-31T23:59:60Z")
	checkPackageLimit(t, "leap second", err)

	_, err = NewDateTime("2024-01-15T10:30:00.0000000001Z")
	checkPackageLimit(t, "fraction finer than a nanosecond", err)

	_, err = NewDateTime("9999-12-31T23:59:59-01:00")
	checkPackageLimit(t, "year after 9999 in UTC", err)

	huge, err := NewDecimal(
		testDigitOne + strings.Repeat(testZeroText, testDecimalHugeZeros),
	)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	_, err = huge.Float64()
	checkPackageLimit(t, "Decimal.Float64 out of range", err)
}
