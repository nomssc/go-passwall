package test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func Test_toLatency_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   string

		wantCode    int
		wantLatency time.Duration
		wantOK      bool
	}{
		// Valid
		{name: "plain values", in: "200:1.5", wantCode: 200, wantLatency: 1500 * time.Millisecond, wantOK: true},
		{name: "no latency", in: "204:0", wantCode: 204, wantLatency: 0, wantOK: true},
		{name: "surrounding whitespace", in: "  200:0.25 \n", wantCode: 200, wantLatency: 250 * time.Millisecond, wantOK: true},
		{name: "timeout code", in: "0:3.5", wantCode: 0, wantLatency: 3500 * time.Millisecond, wantOK: true},
		{name: "other code", in: "500:12.75", wantCode: 500, wantLatency: 12750 * time.Millisecond, wantOK: true},
		{name: "whole seconds", in: "200:1", wantCode: 200, wantLatency: time.Second, wantOK: true},

		// Invalid
		{name: "empty", in: ""},
		{name: "only spaces", in: "   "},
		{name: "only whitespace", in: " \t\n"},
		{name: "no separator", in: "200"},
		{name: "empty code", in: ":1.5"},
		{name: "empty latency", in: "200:"},
		{name: "code is not a number", in: "abc:1.5"},
		{name: "latency is not a number", in: "200:abc"},
		{name: "comma as a decimal separator", in: "200:1,5"},
		{name: "two separators", in: "200:1.5:2"},
		{name: "space around the separator", in: "200 : 1.5"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, latency, ok := toLatency(tt.in)

			require.Equal(t, tt.wantCode, code)
			require.Equal(t, tt.wantLatency, latency)
			require.Equal(t, tt.wantOK, ok)
		})
	}
}
