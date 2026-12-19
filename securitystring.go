package ocpp16types

import (
	"errors"
	"strconv"
	"unicode/utf8"
)

// stringType is the OCPP type name of the field type string[0..N] of the
// Security Whitepaper.
const stringType = "string"

// checkString checks a field of field type string[0..maxLen] of the
// Security Whitepaper, such as location of [FirmwareType] (section 6.9). It
// returns nil when value has at most maxLen characters and is printable
// ASCII. Otherwise it returns one [*ValidationError] for each rule that
// fails, joined with [errors.Join]. Each one wraps [ErrInvalidValue]:
//   - Longer than maxLen characters: Type "string" and the field type as
//     Rule, for example "string[0..512]", with section as Section.
//   - Not printable ASCII: Rule "Only printable ASCII allowed.", Section
//     "2.2". The whitepaper does not define string, so the definition of
//     OCPP 1.6 section 2.2 applies.
//
// An empty value is valid: the minimum length is 0.
func checkString(field, value string, maxLen int, section string) error {
	return errors.Join(
		checkStringLength(field, value, maxLen, section),
		checkCharacters(field, value, isPrintableASCII),
	)
}

// checkPEMString is checkString for a field that holds a PEM encoded
// certificate, such as signingCertificate of [FirmwareType]. Requirement
// A00.FR.507 of the Security Whitepaper (section 2.6.1) says that
// certificates "SHALL be stored and transmitted in the X.509 format encoded
// in Privacy-Enhanced Mail (PEM) format", and PEM text has line breaks. So
// such a field also accepts the line break characters CR (13) and LF (10).
func checkPEMString(field, value string, maxLen int, section string) error {
	return errors.Join(
		checkStringLength(field, value, maxLen, section),
		checkCharacters(field, value, isPEMText),
	)
}

// checkStringLength returns nil when value has at most maxLen characters,
// and otherwise a [*ValidationError] with the field type as Rule. The
// length counts characters, not bytes.
func checkStringLength(field, value string, maxLen int, section string) error {
	if utf8.RuneCountInString(value) <= maxLen {
		return nil
	}

	return invalidValue(
		field,
		stringType,
		value,
		"string[0.."+strconv.Itoa(maxLen)+"]",
		section,
	)
}

// checkCharacters returns nil when allowed reports true for value, and
// otherwise the [*ValidationError] of section 2.2 for field.
func checkCharacters(
	field, value string,
	allowed func(value string) bool,
) error {
	if allowed(value) {
		return nil
	}

	return invalidValue(
		field,
		stringType,
		value,
		printableASCIIRule,
		printableASCIISection,
	)
}

// isPEMText reports whether every byte of value is printable ASCII or a
// line break (CR or LF), the characters of PEM text.
func isPEMText(value string) bool {
	for i := range len(value) {
		if value[i] == carriageReturn || value[i] == lineFeed {
			continue
		}

		if value[i] < asciiPrintableMin || value[i] > asciiPrintableMax {
			return false
		}
	}

	return true
}

// carriageReturn and lineFeed are the line break characters of PEM text.
const (
	carriageReturn = '\r'
	lineFeed       = '\n'
)

// charCount returns the length of value in characters, as text, for the
// String method of a class with a long field. For example "1200 chars".
func charCount(value string) string {
	return countOf(utf8.RuneCountInString(value), "char")
}
