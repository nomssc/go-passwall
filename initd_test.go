package gopasswall

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

// fakeController implements Controller and records every invocation.
type fakeController struct {
	calls []string
	ctx   context.Context
	err   error
}

func (f *fakeController) record(method string, ctx context.Context) error {
	f.calls = append(f.calls, method)
	f.ctx = ctx

	return f.err
}

func (f *fakeController) StartContext(ctx context.Context) error {
	return f.record("start", ctx)
}

func (f *fakeController) StopContext(ctx context.Context) error {
	return f.record("stop", ctx)
}

func (f *fakeController) RestartContext(ctx context.Context) error {
	return f.record("restart", ctx)
}

func (f *fakeController) EnableContext(ctx context.Context) error {
	return f.record("enable", ctx)
}

func (f *fakeController) DisableContext(ctx context.Context) error {
	return f.record("disable", ctx)
}

func Test_InitD_Methods_Unit(t *testing.T) {
	tests := []struct {
		name string
		call func(*InitD) error
		want string
	}{
		{name: "start", call: (*InitD).Start, want: "start"},
		{name: "stop", call: (*InitD).Stop, want: "stop"},
		{name: "restart", call: (*InitD).Restart, want: "restart"},
		{name: "enable", call: (*InitD).Enable, want: "enable"},
		{name: "disable", call: (*InitD).Disable, want: "disable"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeController{}
			i := &InitD{control: fake}

			require.NoError(t, tt.call(i))
			require.Equal(t, []string{tt.want}, fake.calls)
			require.NotNil(t, fake.ctx)
		})
	}
}

func Test_InitD_MethodsContext_Unit(t *testing.T) {
	type ctxKey struct{}

	ctx := context.WithValue(context.Background(), ctxKey{}, "marker")

	tests := []struct {
		name string
		call func(*InitD, context.Context) error
		want string
	}{
		{name: "start", call: (*InitD).StartContext, want: "start"},
		{name: "stop", call: (*InitD).StopContext, want: "stop"},
		{name: "restart", call: (*InitD).RestartContext, want: "restart"},
		{name: "enable", call: (*InitD).EnableContext, want: "enable"},
		{name: "disable", call: (*InitD).DisableContext, want: "disable"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeController{}
			i := &InitD{control: fake}

			require.NoError(t, tt.call(i, ctx))
			require.Equal(t, []string{tt.want}, fake.calls)
			require.Equal(t, ctx, fake.ctx)
		})
	}
}

func Test_InitD_Error_Unit(t *testing.T) {
	boom := errors.New("boom")
	fake := &fakeController{err: boom}
	i := &InitD{control: fake}

	require.ErrorIs(t, i.Start(), boom)
	require.ErrorIs(t, i.RestartContext(context.Background()), boom)
}
