package ping

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func Test_parse_Valid_Unit(t *testing.T) {
	tests := []struct {
		name  string
		in    string
		code  int
		delay time.Duration
		ok    bool
	}{
		{name: "zero code and delay", in: "0:0", code: 0, delay: 0, ok: true},
		{name: "positive code and delay", in: "200:2.5", code: 200, delay: 2500000000, ok: true},
		{name: "negative code rejected", in: "-1:1.0", ok: false},
		{name: "negative delay rejected", in: "0:-1.0", ok: false},
		{name: "nan delay rejected", in: "0:nan", ok: false},
		{name: "inf delay rejected", in: "0:inf", ok: false},
		{name: "empty", in: "", ok: false},
		{name: "no colon", in: "abc", ok: false},
		{name: "three parts", in: "1:2:3", ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			code, delay, ok := parse(tt.in)

			// Assert
			require.Equal(t, tt.ok, ok)
			if ok {
				require.Equal(t, tt.code, code)
				require.Equal(t, tt.delay, delay)
			}
		})
	}
}

func Test_parse_Invalid_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   string
	}{
		{name: "non-numeric code", in: "abc:1.0"},
		{name: "negative delay", in: "0:-1.0"},
		{name: "empty delay", in: ":1.0"},
		{name: "only code", in: "1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			_, _, ok := parse(tt.in)

			// Assert
			require.False(t, ok)
		})
	}
}
