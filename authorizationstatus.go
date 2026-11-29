package ocpp16types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = AuthorizationStatus("")

// AuthorizationStatus is the OCPP 1.6 enumeration AuthorizationStatus:
// "Status in a response to an Authorize.req."
//
// AuthorizationStatus is the status field of [IdTagInfo] (section 7.27),
// so it is not only in Authorize.conf: IdTagInfo is also in
// StartTransaction.conf, StopTransaction.conf and, through
// [AuthorizationData] (section 7.1), SendLocalList.req. The spec text above
// is quoted as written in section 7.2.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 1.6 Edition 2, section 7.2 AuthorizationStatus.
type AuthorizationStatus string

// [AuthorizationStatus] values, as defined in OCPP 1.6 Edition 2, section 7.2.
const (
	// AuthorizationStatusAccepted is "Accepted": "Identifier is allowed
	// for charging."
	AuthorizationStatusAccepted AuthorizationStatus = "Accepted"
	// AuthorizationStatusBlocked is "Blocked": "Identifier has been
	// blocked. Not allowed for charging."
	AuthorizationStatusBlocked AuthorizationStatus = "Blocked"
	// AuthorizationStatusExpired is "Expired": "Identifier has expired.
	// Not allowed for charging."
	AuthorizationStatusExpired AuthorizationStatus = "Expired"
	// AuthorizationStatusInvalid is "Invalid": "Identifier is unknown.
	// Not allowed for charging."
	AuthorizationStatusInvalid AuthorizationStatus = "Invalid"
	// AuthorizationStatusConcurrentTx is "ConcurrentTx": "Identifier is
	// already involved in another transaction and multiple transactions
	// are not allowed. (Only relevant for a StartTransaction.req.)"
	// The Central System sends it in StartTransaction.conf, the answer to
	// a StartTransaction.req.
	AuthorizationStatusConcurrentTx AuthorizationStatus = "ConcurrentTx"
)

// IsValid reports whether the value is one of the [AuthorizationStatus] values
// in OCPP 1.6 Edition 2, section 7.2.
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

// String returns the value as written in the spec.
func (a AuthorizationStatus) String() string {
	return string(a)
}

// ParseAuthorizationStatus returns the [AuthorizationStatus] whose value is
// exactly input, as spelled in OCPP 1.6 Edition 2, section 7.2. The match is
// case-sensitive and input is not trimmed. For example,
// ParseAuthorizationStatus("Accepted") returns AuthorizationStatusAccepted, but
// ParseAuthorizationStatus("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     AuthorizationStatus values of section 7.2.
func ParseAuthorizationStatus(input string) (AuthorizationStatus, error) {
	return parseEnum[AuthorizationStatus](input, "AuthorizationStatus", "7.2")
}
