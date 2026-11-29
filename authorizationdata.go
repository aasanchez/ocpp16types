package ocpp16types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*AuthorizationData)(nil)

// AuthorizationDataInput represents the raw input data for creating an
// AuthorizationData entry in the local authorization li
type AuthorizationDataInput struct {
	// Required: The identifier to be authorized.
	IdTag string
	// Optional: Authorization status information for this idTag.
	// When omitted in a Differential update, the entry is deleted.
	IdTagInfo *IdTagInfoInput
}

// IdTagInfoInput represents the raw input data for IdTagInfo.
type IdTagInfoInput struct {
	// Required: Authorization status.
	Status string
	// Optional: Expiry date in RFC3339 format.
	ExpiryDate *string
	// Optional: Parent identifier tag.
	ParentIdTag *string
}

// AuthorizationData represents an entry in the local authorization list.
type AuthorizationData struct {
	idTag     IdToken
	idTagInfo *IdTagInfo
}

// IdTag returns idTag (OCPP 1.6, 7.1): "The identifier to which this
// authorization applies."
func (a AuthorizationData) IdTag() IdToken {
	return a.idTag
}

// IdTagInfo returns a defensive copy of the authorization info, or nil if not set.
func (a AuthorizationData) IdTagInfo() *IdTagInfo {
	if a.idTagInfo == nil {
		return nil
	}

	copiedIdTagInfo := *a.idTagInfo

	return &copiedIdTagInfo
}

// String implements the fmt.Stringer interface, returning a human-readable
// representation of the AuthorizationData for debugging purposes.
func (a AuthorizationData) String() string {
	result := "AuthorizationData{IdTag: " + a.idTag.String()

	if a.idTagInfo != nil {
		result += ", IdTagInfo: " + a.idTagInfo.String()
	}

	result += "}"

	return result
}

// NewAuthorizationData creates a new AuthorizationData from the given input.
// It checks every field and returns an error that joins one
// *ValidationError for each rule that fails (see ValidationErrors):
//   - IdTag exceeds 20 characters or contains invalid chars (an empty
//     IdTag is a valid CiString20Type)
//   - IdTagInfo.Status is invalid (when IdTagInfo is provided)
//   - IdTagInfo.ExpiryDate (if provided) is not a valid dateTime
//   - IdTagInfo.ParentIdTag (if provided) exceeds 20 characters or contains
//     invalid chars
func NewAuthorizationData(
	input AuthorizationDataInput,
) (AuthorizationData, error) {
	var errs []error

	ciString, err := NewCiString20Type(input.IdTag)
	if err != nil {
		errs = append(errs, inField("idTag", err))
	}

	var idTagInfo *IdTagInfo

	if input.IdTagInfo != nil {
		info, err := buildIdTagInfo(*input.IdTagInfo)
		if err != nil {
			errs = append(errs, inField("idTagInfo", err))
		} else {
			idTagInfo = &info
		}
	}

	if len(errs) > errCountZero {
		return AuthorizationData{}, errors.Join(errs...)
	}

	return AuthorizationData{
		idTag:     NewIdToken(ciString),
		idTagInfo: idTagInfo,
	}, nil
}

// buildIdTagInfo builds an IdTagInfo (section 7.27) from input. It checks
// every field and joins the errors.
func buildIdTagInfo(input IdTagInfoInput) (IdTagInfo, error) {
	var errs []error

	idTagInfo, err := NewIdTagInfo(AuthorizationStatus(input.Status))
	if err != nil {
		errs = append(errs, err)
	}

	if input.ExpiryDate != nil {
		expiryDate, err := NewDateTime(*input.ExpiryDate)
		if err != nil {
			errs = append(errs, inField("expiryDate", err))
		} else {
			idTagInfo = idTagInfo.WithExpiryDate(expiryDate)
		}
	}

	if input.ParentIdTag != nil {
		ciString, err := NewCiString20Type(*input.ParentIdTag)
		if err != nil {
			errs = append(errs, inField("parentIdTag", err))
		} else {
			idTagInfo = idTagInfo.WithParentIdTag(NewIdToken(ciString))
		}
	}

	if len(errs) > errCountZero {
		return IdTagInfo{}, errors.Join(errs...)
	}

	return idTagInfo, nil
}
