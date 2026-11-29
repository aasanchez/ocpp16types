package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*IdToken)(nil)

// IdToken is the OCPP 1.6 IdToken type (section 7.28): "Contains the
// identifier to use for authorization. It is a case insensitive string."
// Its field type is [CiString20Type], so the value has at most 20 printable
// ASCII characters and can be empty.
//
// The Go name follows the spec spelling (IdToken, not IDToken). See
// CONTRIBUTING.md, "Naming".
//
// Spec: OCPP 1.6 Edition 2, section 7.28 IdToken.
type IdToken struct {
	value CiString20Type
}

// NewIdToken creates a new [IdToken] from a [CiString20Type] value.
//
// It takes a CiString20Type, not a string, because section 7.28 defines the
// field type of IdToken as CiString20Type. Build the value with
// [NewCiString20Type], which checks the rules of that type (at most 20
// printable ASCII characters). No other rule applies, so this constructor
// cannot fail.
//
// Spec: OCPP 1.6 Edition 2, section 7.28 IdToken.
func NewIdToken(value CiString20Type) IdToken {
	return IdToken{value: value}
}

// Value returns the value of the [IdToken] in its spec type, [CiString20Type]
// (section 7.28), with the case as received. Call Value on the result to get
// the Go string. Compare two IdTokens with Equal, not ==: section 7.28 says
// an IdToken "is a case insensitive string".
func (i IdToken) Value() CiString20Type {
	return i.value
}

// String returns the string representation of the [IdToken].
func (i IdToken) String() string {
	return i.value.Value()
}

// Equal reports whether i and other hold the same identifier, ignoring
// case. Section 7.28 says an [IdToken] "is a case insensitive string", so
// "ABC123" and "abc123" identify the same token. Use Equal, not ==, to
// compare idTags, for example against the Local Authorization List or the
// Authorization Cache. A map key compares the same way as ==, so a
// map[IdToken]IdTagInfo keeps "ABC123" and "abc123" as two keys. For a key
// that ignores case, use strings.ToLower(i.String()).
func (i IdToken) Equal(other IdToken) bool {
	return i.value.Equal(other.value)
}
