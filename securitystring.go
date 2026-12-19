package ocpp16types

import (
	"strconv"
	"unicode/utf8"
)

// stringType is the OCPP type name of the field type string[0..N] of the
// Security Whitepaper.
const stringType = "string"

// checkStringLength checks a field of field type string[0..maxLen] of the
// Security Whitepaper, such as location of [FirmwareType] (section 6.9). It
// returns nil when value has at most maxLen characters, and otherwise a
// [*ValidationError] that wraps [ErrInvalidValue], with the field type as
// Rule, for example "string[0..512]". The length counts characters, not
// bytes. An empty value is valid: the minimum length is 0.
//
// The package does not check the encoding: OCPP-J requires UTF-8 for the
// whole message, and that rule belongs to the transport library.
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

// charCount returns the length of value in characters, as text, for the
// String method of a class with a long field. For example "1200 chars".
func charCount(value string) string {
	return countOf(utf8.RuneCountInString(value), "char")
}
