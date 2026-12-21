//go:build !functional && !integration

package ocpp16types

import "testing"

func TestIsPrintableASCII(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value string
		want  bool
	}{
		{name: "empty", value: "", want: true},
		{name: "space (32)", value: " ", want: true},
		{name: "tilde (126)", value: "~", want: true},
		{name: "all printable", value: "ABC xyz 0-9 !~", want: true},
		{name: "unit separator (31)", value: "\x1f", want: false},
		{name: "DEL (127)", value: "\x7f", want: false},
		{name: "NUL", value: "a\x00b", want: false},
		{name: "multi-byte UTF-8", value: "°", want: false},
		{name: "invalid UTF-8", value: "\xff", want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if got := isPrintableASCII(test.value); got != test.want {
				t.Errorf(
					"isPrintableASCII(%q) = %v, want %v",
					test.value,
					got,
					test.want,
				)
			}
		})
	}
}
