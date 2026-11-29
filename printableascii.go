package ocpp16types

// Printable ASCII range boundaries.
//
// OCPP 1.6 Edition 2, section 2.2 (Definitions), says of both CiString and
// String: "Only printable ASCII allowed." Printable ASCII is the range from
// the space character (32) to the tilde character (126).
//
// Section 2.2 is part of chapter 2, Terminology and Conventions, which
// section 2.1 leaves out of the normative sections. The package still
// checks the rule, because section 2.2 is the only place that defines
// CiString and String.
const (
	asciiPrintableMin = 32  // Space character
	asciiPrintableMax = 126 // Tilde character
)

// isPrintableASCII reports whether every byte of value is printable ASCII
// (32-126), as section 2.2 requires for CiString and String fields. An empty
// value is printable ASCII.
func isPrintableASCII(value string) bool {
	for i := range len(value) {
		if value[i] < asciiPrintableMin || value[i] > asciiPrintableMax {
			return false
		}
	}

	return true
}

// printableASCIIRule and printableASCIISection are the Rule and Section of
// the [*ValidationError] for a value that is not printable ASCII.
const (
	printableASCIIRule    = "Only printable ASCII allowed."
	printableASCIISection = "2.2"
)
