package ocpp16types

import (
	"errors"
	"strconv"
	"strings"
)

var (
	// ErrEmptyValue is the sentinel error for an empty value where the
	// spec does not allow an empty value. For example, an empty dateTime
	// (section 3.15), an empty decimal, the empty string given to a
	// Parse<Enum> function, or a required class field that is not set,
	// such as the status of [IdTagInfo] (section 7.27). Every constructor and
	// Parse function follows this rule: an empty input that is not allowed
	// wraps ErrEmptyValue, never [ErrInvalidValue]. A CiString can be empty
	// (sections 7.15 to 7.19), so NewCiString20Type("") returns no error.
	// Use [errors.Is] to check for it.
	ErrEmptyValue = errors.New("value cannot be empty")

	// ErrInvalidValue is the sentinel error for a value that is not empty
	// and breaks a rule of the OCPP 1.6 spec, for example a CiString that
	// is too long (sections 7.15 to 7.19) or a value that is not in an
	// enumeration. It is also the sentinel error for a package limit: a
	// value that the spec allows but that the package cannot hold or
	// convert. There are five: a leap second, a fraction finer than a
	// nanosecond and a year outside 0000 to 9999 in UTC in [NewDateTime],
	// an int outside the signed 32-bit range in [NewInteger], and a value
	// that [Decimal.Float64] cannot convert.
	// For a package limit, [ValidationError] Section is empty and Rule
	// starts with "package limit: ". The godoc of each constructor lists
	// the rules it checks and the spec section of each rule. Use
	// [errors.Is] to check for it.
	ErrInvalidValue = errors.New("invalid value")
)

// specName is the name of the specification that [ValidationError] cites.
const specName = "OCPP 1.6 section "

// securitySection starts the Section of a rule that the Security Whitepaper
// states, such as "Security 6.9". The whitepaper numbers its sections from 1,
// like OCPP 1.6 Edition 2, so the prefix tells the two apart.
const securitySection = "Security "

// securitySpecName is the name that [ValidationError.Error] prints for a
// rule of the Security Whitepaper.
const securitySpecName = "OCPP 1.6 Security section "

// ValidationError describes one value that breaks a rule of the OCPP 1.6
// specification, or a package limit (see [ErrInvalidValue]). Every
// constructor in this package returns its validation failures as
// *ValidationError values.
//
// A *ValidationError wraps [ErrInvalidValue] or [ErrEmptyValue], so [errors.Is]
// still works. Use [errors.AsType] (or [errors.As]) to read the field, the OCPP
// type, the rejected value, the rule and the spec section:
//
//	if validationErr, ok := errors.AsType[*ValidationError](err); ok {
//		fmt.Println(validationErr.Field, validationErr.Section)
//	}
//
// A constructor that checks many fields, such as [NewChargingProfile], can
// return one error that joins several *ValidationError values.
// errors.AsType returns the first one. [ValidationErrors] returns all of them.
//
// ValidationError is not an OCPP 1.6 type: the spec defines no error type.
// Its Section field holds the section of the rule that failed.
type ValidationError struct {
	// Field is the path to the field, in the spec spelling, from the type
	// that the constructor builds. For example,
	// "chargingSchedule.chargingSchedulePeriod[0].limit". Field is empty
	// when the constructor builds one value and not a class, for example
	// [NewInteger] or [NewCiString20Type].
	Field string
	// Type is the OCPP type of the field, as the spec names it. For example
	// "CiString20Type", "integer", "decimal", "dateTime" or
	// "ChargingRateUnitType".
	Type string
	// Value is the rejected value as text, exactly as received and with no
	// length limit. It is empty when the value is missing.
	//
	// Error does not include Value. The value can be an idTag (an RFID
	// token, section 7.28) or a very long input, and many apps log
	// err.Error(). Read Value only where your app has decided that it is
	// safe to show or log it.
	Value string
	// Rule is the rule that the value breaks. Where the spec states the
	// rule, Rule is the exact spec text, with its capital letters and final
	// period: a sentence of the spec, or the type in a spec table, such as
	// "integer >=0" (section 7.8). Where the package adds a note, such as
	// the errata item or the cardinality of a table, the note follows the
	// spec text in square brackets. For example: "The startPeriod of the
	// first ChargingSchedulePeriod SHALL always be 0. [errata v4.0 item
	// 4.17]" and "Required. One or more measured values [cardinality
	// 1..*]". For a package limit, Rule starts with "package limit: " and
	// names the limit. For a rule that
	// the package states in its own words, such as the RFC 3339 profile of
	// dateTime (section 3.15), Rule says where the rule comes from. Error
	// prints a shorter form (see [ValidationError.Error]).
	Rule string
	// Section is the section of OCPP 1.6 Edition 2 that states the rule,
	// for example "7.14". For a rule of the Security Whitepaper ("Improved
	// security for OCPP 1.6-J", Edition 4), Section starts with "Security ",
	// for example "Security 6.9", because the whitepaper numbers its
	// sections from 1 too. It is empty when no section states the rule, in
	// two cases:
	//   - A package limit, such as a leap second, which time.Time cannot
	//     hold. Rule then starts with "package limit: ".
	//   - The decimal notation that [NewDecimal] checks. Chapter 7 uses the
	//     field type decimal but has no section that defines its notation.
	//     Rule then starts with "decimal notation: ".
	//
	// To find a package limit, check the Rule prefix, not an empty Section.
	Section string
	// Err is [ErrInvalidValue] or [ErrEmptyValue].
	Err error
}

// Error returns the error in the form
// "field: invalid value (N bytes): rule (Type, OCPP 1.6 section N)". It
// leaves out the parts that are empty. For a rule of the Security
// Whitepaper, the end reads "(Type, OCPP 1.6 Security section N)".
//
// The rule follows the Go convention for error strings: Error drops a
// leading "Required. " or "Optional. " and a final period from Rule, and
// writes its first letter in lower case. For example, the Rule "Required.
// The unit of measure Limit is expressed in." prints as "the unit of
// measure Limit is expressed in". Rule keeps the exact spec text.
//
// Error never includes the rejected value, only its length in bytes. The
// value can be an idTag (an RFID token, section 7.28) or an input of any
// size, and it must not reach the logs of the app by default. The app
// decides whether to show the value: it can read the Value field.
func (e *ValidationError) Error() string {
	var text strings.Builder

	if e.Field != "" {
		text.WriteString(e.Field)
		text.WriteString(": ")
	}

	if e.Err != nil {
		text.WriteString(e.Err.Error())
	}

	if !errors.Is(e.Err, ErrEmptyValue) {
		text.WriteString(" (")
		text.WriteString(byteCount(len(e.Value)))
		text.WriteString(")")
	}

	if rule := errorRule(e.Rule); rule != "" {
		text.WriteString(": ")
		text.WriteString(rule)
	}

	if source := errorSource(e.Type, e.Section); source != "" {
		text.WriteString(" (" + source + ")")
	}

	return text.String()
}

// errorSource returns the type and the spec section that Error prints at
// the end, for example "CiString20Type, OCPP 1.6 section 7.13" or
// "FirmwareType, OCPP 1.6 Security section 6.9". It returns "" when both
// are empty.
func errorSource(typeName, section string) string {
	switch {
	case section == "":
		return typeName
	case typeName == "":
		return sectionSource(section)
	default:
		return typeName + ", " + sectionSource(section)
	}
}

// sectionSource returns section with the name of its specification, for
// example "OCPP 1.6 section 7.13" or, for "Security 6.9", "OCPP 1.6
// Security section 6.9".
func sectionSource(section string) string {
	if number, ok := strings.CutPrefix(section, securitySection); ok {
		return securitySpecName + number
	}

	return specName + section
}

// errorRule returns rule in the form of a Go error string, for Error. It
// drops a leading "Required. " or "Optional. " (the cardinality, which the
// error already states), drops a final period and writes the first letter
// in lower case, unless the first word is an acronym or a keyword in
// capitals such as "RFC" or "SHALL". Rule keeps the exact spec text.
func errorRule(rule string) string {
	for _, prefix := range []string{"Required. ", "Optional. "} {
		rule = strings.TrimPrefix(rule, prefix)
	}

	rule = strings.TrimSuffix(rule, ".")

	word, _, _ := strings.Cut(rule, " ")
	if word == "" || isCapitalWord(word) {
		return rule
	}

	return lowerFirstByte(rule)
}

// lowerFirstByte returns text with its first byte in lower case. text is not
// empty.
func lowerFirstByte(text string) string {
	const firstLength = 1

	return strings.ToLower(text[:firstLength]) + text[firstLength:]
}

// isCapitalWord reports whether word has two or more letters and its second
// byte is an upper case ASCII letter, as in "RFC", "ISO" or "SHALL".
func isCapitalWord(word string) bool {
	const (
		minLength    = 2
		secondLetter = 1
	)

	return len(word) >= minLength &&
		word[secondLetter] >= 'A' && word[secondLetter] <= 'Z'
}

// byteCount returns n as "1 byte" or "N bytes".
func byteCount(n int) string {
	return countOf(n, "byte")
}

// itemCount returns n as "1 item" or "N items". String on a class uses it
// to print the length of a list.
func itemCount(n int) string {
	return countOf(n, "item")
}

// countOf returns n followed by noun, with an "s" unless n is 1.
func countOf(count int, noun string) string {
	const singular = 1

	if count != singular {
		noun += "s"
	}

	return strconv.Itoa(count) + " " + noun
}

// Unwrap returns Err, so that errors.Is(err, [ErrInvalidValue]) and
// errors.Is(err, [ErrEmptyValue]) work.
func (e *ValidationError) Unwrap() error {
	return e.Err
}

// ValidationErrors returns every [*ValidationError] in err, in order. It looks
// through errors joined with [errors.Join] and errors wrapped with
// fmt.Errorf. It returns nil if err holds no *ValidationError. It skips a
// nil *ValidationError, so every element of the result is non-nil.
func ValidationErrors(err error) []*ValidationError {
	var found []*ValidationError

	walkValidationErrors(err, func(validationErr *ValidationError) {
		found = append(found, validationErr)
	})

	return found
}

// walkValidationErrors calls visit for every [*ValidationError] in the tree
// of err. It does not look inside a *ValidationError.
func walkValidationErrors(err error, visit func(*ValidationError)) {
	if err == nil {
		return
	}

	//nolint:errorlint // The type switch walks the tree one level at a time.
	switch wrapped := err.(type) {
	case *ValidationError:
		// A typed nil *ValidationError in an error interface is not nil,
		// so the check above does not catch it. It holds no error.
		if wrapped != nil {
			visit(wrapped)
		}
	case interface{ Unwrap() []error }:
		walkEachValidationError(wrapped.Unwrap(), visit)
	case interface{ Unwrap() error }:
		walkValidationErrors(wrapped.Unwrap(), visit)
	default:
		// Any other error holds no *ValidationError.
	}
}

// walkEachValidationError calls walkValidationErrors for each error of
// errs, in order.
func walkEachValidationError(errs []error, visit func(*ValidationError)) {
	for _, inner := range errs {
		walkValidationErrors(inner, visit)
	}
}

// inField adds field to the front of the Field path of every
// [*ValidationError] in err, and returns err. A constructor uses it when a
// field of its class fails, so that the error names the full path, for
// example "chargingSchedulePeriod[0].limit". It returns nil if err is nil.
func inField(field string, err error) error {
	walkValidationErrors(err, func(validationErr *ValidationError) {
		switch {
		case validationErr.Field == "":
			validationErr.Field = field
		case strings.HasPrefix(validationErr.Field, "["):
			validationErr.Field = field + validationErr.Field
		default:
			validationErr.Field = field + "." + validationErr.Field
		}
	})

	return err
}

// invalidValue returns a [*ValidationError] that wraps [ErrInvalidValue].
func invalidValue(
	field, ocppType, value, rule, section string,
) *ValidationError {
	return &ValidationError{
		Field:   field,
		Type:    ocppType,
		Value:   value,
		Rule:    rule,
		Section: section,
		Err:     ErrInvalidValue,
	}
}

// emptyValue returns a [*ValidationError] that wraps [ErrEmptyValue].
func emptyValue(field, ocppType, rule, section string) *ValidationError {
	return &ValidationError{
		Field:   field,
		Type:    ocppType,
		Value:   "",
		Rule:    rule,
		Section: section,
		Err:     ErrEmptyValue,
	}
}

// emptyEnum returns a [*ValidationError] that wraps [ErrEmptyValue] for an
// empty value of the enumeration ocppType, defined in the given spec
// section. The empty string is not a value of any enumeration.
func emptyEnum(field, ocppType, section string) *ValidationError {
	return emptyValue(
		field,
		ocppType,
		"the empty string is not a value of the "+ocppType+" enumeration",
		section,
	)
}

// enumRule returns the rule that a value of the enumeration ocppType
// breaks when it is not one of the values of ocppType.
func enumRule(ocppType string) string {
	return "not a value of the " + ocppType + " enumeration"
}

// invalidEnum returns a [*ValidationError] for a value that is not one of the
// values of the enumeration ocppType, defined in the given spec section.
func invalidEnum(field, ocppType, value, section string) *ValidationError {
	return invalidValue(field, ocppType, value, enumRule(ocppType), section)
}
