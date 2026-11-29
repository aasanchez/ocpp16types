package ocpp16types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*KeyValue)(nil)

// KeyValueInput holds the raw fields of a KeyValue (section 7.29).
// NewKeyValue validates them.
type KeyValueInput struct {
	// Key is key, CiString50Type, 1..1. Spec: "Required." It can be empty.
	Key string
	// Readonly is readonly, boolean, 1..1. Spec: "Required. False if the
	// value can be set with the ChangeConfiguration message."
	Readonly bool
	// Value is value, CiString500Type, 0..1. Spec: "Optional. If key is
	// known but not set, this field may be absent." Set it to nil to leave
	// the field absent.
	Value *string
}

// KeyValue is the OCPP 1.6 class KeyValue: "Contains information about a
// specific configuration key. It is returned in GetConfiguration.conf."
//
// Fields: key (CiString50Type, 1..1), readonly (boolean, 1..1) and value
// (CiString500Type, 0..1).
//
// Spec: OCPP 1.6 Edition 2, section 7.29 KeyValue.
type KeyValue struct {
	key      CiString50Type
	readonly bool
	value    *CiString500Type
}

// NewKeyValue creates a new KeyValue from input.
//
// It checks every field and returns an error that joins one
// *ValidationError for each rule that fails (see ValidationErrors). Each
// one wraps ErrInvalidValue unless stated otherwise. The rules:
//   - Key is a CiString50Type: at most 50 printable ASCII characters
//     (sections 7.29, 7.17 and 2.2).
//   - Value, when set, is a CiString500Type: at most 500 printable ASCII
//     characters (sections 7.29, 7.19 and 2.2).
func NewKeyValue(input KeyValueInput) (KeyValue, error) {
	var errs []error

	key, err := NewCiString50Type(input.Key)
	if err != nil {
		errs = append(errs, inField("key", err))
	}

	var value *CiString500Type

	if input.Value != nil {
		val, err := NewCiString500Type(*input.Value)
		if err != nil {
			errs = append(errs, inField("value", err))
		} else {
			value = &val
		}
	}

	if len(errs) > errCountZero {
		return KeyValue{}, errors.Join(errs...)
	}

	return KeyValue{
		key:      key,
		readonly: input.Readonly,
		value:    value,
	}, nil
}

// Key returns key (section 7.29).
func (k KeyValue) Key() CiString50Type {
	return k.key
}

// Readonly returns readonly (section 7.29). Spec: "False if the value can be
// set with the ChangeConfiguration message."
func (k KeyValue) Readonly() bool {
	return k.readonly
}

// Value returns a copy of value (section 7.29), or nil if the field is
// absent. Spec: "If key is known but not set, this field may be absent."
func (k KeyValue) Value() *CiString500Type {
	if k.value == nil {
		return nil
	}

	copiedValue := *k.value

	return &copiedValue
}

// String implements the fmt.Stringer interface, returning a human-readable
// representation of the KeyValue for debugging purposes.
func (k KeyValue) String() string {
	result := "KeyValue{Key: " + k.key.String()

	result += fmt.Sprintf(", Readonly: %t", k.readonly)

	if k.value != nil {
		result += ", Value: " + k.value.String()
	}

	result += "}"

	return result
}
