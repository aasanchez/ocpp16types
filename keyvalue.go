package ocpp16types

import (
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*KeyValue)(nil)

// KeyValueFields holds the validated fields of a [KeyValue] (section 7.29).
// Build Key and Value with [NewCiString50Type] and [NewCiString500Type].
type KeyValueFields struct {
	// Key is key, [CiString50Type], 1..1. Spec: "Required." It can be empty.
	Key CiString50Type
	// Readonly is readonly, boolean, 1..1. Spec: "Required. False if the
	// value can be set with the ChangeConfiguration message."
	Readonly bool
	// Value is value, [CiString500Type], 0..1. Spec: "Optional. If key is
	// known but not set, this field may be absent." Set it to nil to leave
	// the field absent.
	Value *CiString500Type
}

// KeyValue is the OCPP 1.6 class KeyValue: "Contains information about a
// specific configuration key. It is returned in GetConfiguration.conf."
//
// Fields: key ([CiString50Type], 1..1), readonly (boolean, 1..1) and value
// ([CiString500Type], 0..1).
//
// Do not compare two KeyValue values with ==. KeyValue keeps each optional
// field as a pointer to a private copy, so == compares the pointers: two
// values with the same fields are not == when an optional field is set.
// Compare the accessors one by one instead; for an optional field, check for
// nil first, then compare the values.
//
// Spec: OCPP 1.6 Edition 2, section 7.29 KeyValue.
type KeyValue struct {
	key      CiString50Type
	readonly bool
	value    *CiString500Type
}

// NewKeyValue creates a new [KeyValue] from validated fields (section 7.29).
// Section 7.29 states no rule that links the fields, and the CiString
// constructors already check Key and Value, so this constructor cannot
// fail.
func NewKeyValue(fields KeyValueFields) KeyValue {
	return KeyValue{
		key:      fields.Key,
		readonly: fields.Readonly,
		value:    copyPointer(fields.Value),
	}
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

// Value returns a copy of the spec field value (section 7.29), not the whole
// [KeyValue], or nil if the field is absent. Spec: "If key is known but not
// set, this field may be absent."
//
// Value is the accessor of the field named value, like Key and Readonly for
// the other fields. It returns the field in its spec type, [*CiString500Type].
// Call Value on the result to get the Go string.
func (k KeyValue) Value() *CiString500Type {
	if k.value == nil {
		return nil
	}

	copiedValue := *k.value

	return &copiedValue
}

// String returns a text form of the [KeyValue] for debugging. It lists
// each field that is set, in spec order, under its spec field name.
// For example:
//
//	KeyValue{key: HeartbeatInterval, readonly: false, value: 300}
//
// The format may change between releases; do not parse it.
func (k KeyValue) String() string {
	result := "KeyValue{key: " + k.key.String()
	result += fmt.Sprintf(", readonly: %t", k.readonly)

	if k.value != nil {
		result += ", value: " + k.value.String()
	}

	result += "}"

	return result
}
