package invocation

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_ProcessContext_InvalidInput_Unit(t *testing.T) {
	tests := []struct {
		name      string
		command   string
		arguments []string
		wantErr   error
		wantMsg   string
	}{
		{name: "empty command", command: "", arguments: []string{"x"}, wantErr: ErrNoCommand, wantMsg: "invalid argument, no command"},
		{name: "blank command", command: " \t\n", arguments: []string{"x"}, wantErr: ErrNoCommand, wantMsg: "invalid argument, no command"},
		{name: "no arguments", command: "test", arguments: nil, wantErr: ErrNoArguments, wantMsg: "invalid argument, no arguments"},
		{name: "empty arguments", command: "test", arguments: []string{}, wantErr: ErrNoArguments, wantMsg: "invalid argument, no arguments"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := New()

			out, code, err := inv.ProcessContext(context.Background(), tt.command, tt.arguments...)

			require.Equal(t, "", out)
			require.Zero(t, code)
			require.ErrorIs(t, err, ErrInvalidArgument)
			require.ErrorIs(t, err, tt.wantErr)
			require.EqualError(t, err, tt.wantMsg)
		})
	}
}

func Test_ProcessContext_Success_Unit(t *testing.T) {
	// Real subprocess via sh.
	sh := "sh"
	out, code, err := New().ProcessContext(context.Background(), sh, "-c", "printf 'hello'")
	require.NoError(t, err)
	require.Zero(t, code)
	require.Equal(t, "hello", out)

	out, code, err = New().ProcessContext(context.Background(), sh, "-c", "printf '  trimmed  '")
	require.NoError(t, err)
	require.Zero(t, code)
	require.Equal(t, "trimmed", out)

	out, code, err = New().ProcessContext(context.Background(), sh, "-c", ":")
	require.NoError(t, err)
	require.Zero(t, code)
	require.Equal(t, "", out)
}

func Test_ProcessContext_Failure_Unit(t *testing.T) {
	out, code, err := New().ProcessContext(context.Background(), "sh", "-c", "printf out; printf 'boom\n' >&2; exit 7")
	require.Equal(t, "", out)
	require.Equal(t, 7, code)
	require.EqualError(t, err, "boom")

	out, code, err = New().ProcessContext(context.Background(), "sh", "-c", "printf '  boom  \n' >&2; exit 3")
	require.Equal(t, "", out)
	require.Equal(t, 3, code)
	require.EqualError(t, err, "boom")

	out2, code2, err2 := New().ProcessContext(context.Background(), "sh", "-c", "exit 7")
	require.Equal(t, "", out2)
	require.Equal(t, 7, code2)
	require.Error(t, err2)
	require.Contains(t, err2.Error(), "exit status 7")
}
