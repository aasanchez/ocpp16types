//go:build !functional && !integration

package ocpp16types

import "testing"

func TestNewKeyValue_WithValue(t *testing.T) {
	t.Parallel()

	key, err := NewCiString50Type("HeartbeatInterval")
	if err != nil {
		t.Fatalf("NewCiString50Type() error = %v", err)
	}

	value, err := NewCiString500Type("300")
	if err != nil {
		t.Fatalf("NewCiString500Type() error = %v", err)
	}

	fields := KeyValueFields{Key: key, Readonly: true, Value: &value}
	keyValue := NewKeyValue(fields)

	*fields.Value = CiString500Type{}

	wantString(t, "Key()", keyValue.Key().String(), "HeartbeatInterval")
	wantString(t, "Value()", keyValue.Value().String(), "300")

	if !keyValue.Readonly() {
		t.Errorf(ErrorMethodMismatch, "Readonly()", keyValue.Readonly(), true)
	}

	wantString(
		t,
		"String()",
		keyValue.String(),
		"KeyValue{key: HeartbeatInterval, readonly: true, value: 300}",
	)
}

func TestNewKeyValue_WithoutValue(t *testing.T) {
	t.Parallel()

	// "If key is known but not set, this field may be absent." (7.29)
	keyValue := NewKeyValue(KeyValueFields{
		Key:      CiString50Type{},
		Readonly: false,
		Value:    nil,
	})

	if keyValue.Value() != nil {
		t.Errorf("Value() = %v, want nil", keyValue.Value())
	}

	wantString(
		t,
		"String()",
		keyValue.String(),
		"KeyValue{key: , readonly: false}",
	)
}
