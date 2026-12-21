//go:build !functional && !integration

package ocpp16types_test

import (
	"fmt"

	types "github.com/evcorehq/ocpp16types"
)

func ExampleNewKeyValue() {
	key, err := types.NewCiString50Type("HeartbeatInterval")
	if err != nil {
		fmt.Println(err)

		return
	}

	value, err := types.NewCiString500Type("300")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(types.NewKeyValue(types.KeyValueFields{
		Key:      key,
		Readonly: false,
		Value:    &value,
	}))
	// Output:
	// KeyValue{key: HeartbeatInterval, readonly: false, value: 300}
}
