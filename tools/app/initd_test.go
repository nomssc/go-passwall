package app

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

type controllerCall struct {
	method string
	ctx    context.Context
}

// fakeController implements Controller and records every invocation.
type fakeController struct {
	mu    sync.Mutex
	calls []controllerCall
	err   error
}

func (f *fakeController) record(method string, ctx context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.calls = append(f.calls, controllerCall{method: method, ctx: ctx})

	return f.err
}

func (f *fakeController) lastCall() controllerCall {
	f.mu.Lock()
	defer f.mu.Unlock()

	if len(f.calls) == 0 {
		panic("no recorded calls")
	}

	return f.calls[len(f.calls)-1]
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

			call := fake.lastCall()
			require.Equal(t, tt.want, call.method)
			require.NotNil(t, call.ctx)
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

			call := fake.lastCall()
			require.Equal(t, tt.want, call.method)
			require.Equal(t, ctx, call.ctx)
		})
	}
}

func Test_InitD_Error_Unit(t *testing.T) {
	boom := errors.New("boom")
	fake := &fakeController{err: boom}
	i := &InitD{control: fake}

	require.ErrorIs(t, i.Start(), boom)
	require.ErrorIs(t, i.StopContext(context.Background()), boom)
}
