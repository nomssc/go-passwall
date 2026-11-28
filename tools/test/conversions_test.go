package test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_toState_Valid_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want State
		ok   bool
	}{
		{name: "zero code and delay", in: "0:0", want: State{code: 0, delay: 0}, ok: true},
		{name: "positive code and delay", in: "1:2.5", want: State{code: 1, delay: 2500000000}, ok: true},
		{name: "negative code rejected", in: "-1:1.0", want: State{}, ok: false},
		{name: "negative delay rejected", in: "0:-1.0", want: State{}, ok: false},
		{name: "nan delay rejected", in: "0:nan", want: State{}, ok: false},
		{name: "inf delay rejected", in: "0:inf", want: State{}, ok: false},
		{name: "empty", in: "", want: State{}, ok: false},
		{name: "no colon", in: "abc", want: State{}, ok: false},
		{name: "three parts", in: "1:2:3", want: State{}, ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			got, ok := toState(tt.in)

			// Assert
			require.Equal(t, tt.ok, ok)
			if ok {
				require.Equal(t, tt.want, got)
			}
		})
	}
}

func Test_toState_Invalid_Unit(t *testing.T) {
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
			_, ok := toState(tt.in)

			// Assert
			require.False(t, ok)
		})
	}
}
