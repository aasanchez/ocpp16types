package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*IdToken)(nil)

// IdToken is the OCPP 1.6 IdToken type (section 7.28): "Contains the
// identifier to use for authorization. It is a case insensitive string."
// Its field type is CiString20Type, so the value has at most 20 printable
// ASCII characters and can be empty.
//
// The Go name follows the spec spelling (IdToken, not IDToken). See
// CONTRIBUTING.md, "Naming".
type IdToken struct {
	value CiString20Type
}

// NewIdToken creates a new IdToken from a CiString20Type value.
// NewCiString20Type already validates the length and the characters, so this
// constructor cannot fail.
func NewIdToken(ciString20Type CiString20Type) IdToken {
	return IdToken{value: ciString20Type}
}

// Value returns the underlying CiString20Type value of the IdToken.
func (idtoken IdToken) Value() CiString20Type {
	return idtoken.value
}

// String returns the string representation of the IdToken.
func (idtoken IdToken) String() string {
	return idtoken.value.Value()
}
