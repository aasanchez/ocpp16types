package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = AuthorizationStatus("")

// AuthorizationStatus represents the status in a response to an Authorize
// request.
type AuthorizationStatus string

// AuthorizationStatus enumeration values as defined in OCPP 1.6.
const (
	AuthorizationStatusAccepted     AuthorizationStatus = "Accepted"
	AuthorizationStatusBlocked      AuthorizationStatus = "Blocked"
	AuthorizationStatusExpired      AuthorizationStatus = "Expired"
	AuthorizationStatusInvalid      AuthorizationStatus = "Invalid"
	AuthorizationStatusConcurrentTx AuthorizationStatus = "ConcurrentTx"
)

// IsValid checks if the AuthorizationStatus value is valid per OCPP 1.6.
func (a AuthorizationStatus) IsValid() bool {
	switch a {
	case AuthorizationStatusAccepted,
		AuthorizationStatusBlocked,
		AuthorizationStatusExpired,
		AuthorizationStatusInvalid,
		AuthorizationStatusConcurrentTx:
		return true
	default:
		return false
	}
}

// String returns the string representation of AuthorizationStatus.
func (a AuthorizationStatus) String() string {
	return string(a)
}

// ParseAuthorizationStatus returns the AuthorizationStatus whose value is exactly input, as spelled
// in OCPP 1.6 Edition 2, section 7.2. The match is case-sensitive and
// input is not trimmed. For example, ParseAuthorizationStatus("Accepted") returns
// AuthorizationStatusAccepted, but ParseAuthorizationStatus("accepted") returns an error.
//
// ParseAuthorizationStatus returns a *ValidationError that wraps ErrInvalidValue if
// input is not one of the AuthorizationStatus values. This includes an empty input.
func ParseAuthorizationStatus(input string) (AuthorizationStatus, error) {
	return parseEnum[AuthorizationStatus](input, "AuthorizationStatus", "7.2")
}
