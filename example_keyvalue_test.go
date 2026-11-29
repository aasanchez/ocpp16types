package ocpp16types_test

import (
	"fmt"

	st "github.com/aasanchez/ocpp16types"
)

func ExampleNewKeyValue() {
	key, err := st.NewCiString50Type("HeartbeatInterval")
	if err != nil {
		fmt.Println(err)

		return
	}

	value, err := st.NewCiString500Type("300")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(st.NewKeyValue(st.KeyValueFields{
		Key:      key,
		Readonly: false,
		Value:    &value,
	}))
	// Output:
	// KeyValue{Key: HeartbeatInterval, Readonly: false, Value: 300}
}
