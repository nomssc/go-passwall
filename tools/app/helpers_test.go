package app

import (
	"context"
	"sync"
	"testing"

	gouci "github.com/nomssc/go-openwrt/uci"
	"github.com/stretchr/testify/require"
)

// fakeRPC implements Caller and returns a fixed stdout for every query.
type fakeRPC struct {
	mu sync.Mutex

	calls []struct {
		command string
		args    []string
	}

	stdout   string
	err      error
	closed   bool
	closeErr error
}

func (f *fakeRPC) Query(command string, arguments []string) (string, error) {
	return f.QueryContext(context.Background(), command, arguments)
}

func (f *fakeRPC) QueryContext(_ context.Context, command string, arguments []string) (string, error) {
	f.mu.Lock()
	f.calls = append(f.calls, struct {
		command string
		args    []string
	}{command, arguments})
	f.mu.Unlock()

	if f.err != nil {
		return "", f.err
	}

	return f.stdout, nil
}

func (f *fakeRPC) Close() error {
	f.closed = true
	return f.closeErr
}

// mustConfig parses a UCI show output into a Config for tests.
func mustConfig(t *testing.T, raw string) gouci.Config {
	t.Helper()

	config, err := gouci.New("passwall2", &fakeRPC{stdout: raw}).ShowContext(context.Background())
	require.NoError(t, err)

	return config
}

type configCall struct {
	method string
	ctx    context.Context
	value  string
	path   []string
}

// fakeConfig implements Configuerer and records every invocation.
type fakeConfig struct {
	mu sync.Mutex

	calls []configCall

	showConfig gouci.Config
	showErr    error
	getValues  []string
	getErr     error
	err        error
}

func (f *fakeConfig) record(method string, ctx context.Context, value string, path ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.calls = append(f.calls, configCall{
		method: method,
		ctx:    ctx,
		value:  value,
		path:   append([]string(nil), path...),
	})
}

func (f *fakeConfig) lastCall() configCall {
	f.mu.Lock()
	defer f.mu.Unlock()

	if len(f.calls) == 0 {
		panic("no recorded calls")
	}

	return f.calls[len(f.calls)-1]
}

func (f *fakeConfig) CommitContext(ctx context.Context, path ...string) error {
	f.record("CommitContext", ctx, "", path...)
	return f.err
}

func (f *fakeConfig) RevertContext(ctx context.Context, path ...string) error {
	f.record("RevertContext", ctx, "", path...)
	return f.err
}

func (f *fakeConfig) AddContext(ctx context.Context, tt string) (string, error) {
	f.record("AddContext", ctx, tt)
	return "", f.err
}

func (f *fakeConfig) DeleteContext(ctx context.Context, path ...string) error {
	f.record("DeleteContext", ctx, "", path...)
	return f.err
}

func (f *fakeConfig) SetContext(ctx context.Context, value string, path ...string) error {
	f.record("SetContext", ctx, value, path...)
	return f.err
}

func (f *fakeConfig) AddListContext(ctx context.Context, value string, path ...string) error {
	f.record("AddListContext", ctx, value, path...)
	return f.err
}

func (f *fakeConfig) DeleteListContext(ctx context.Context, value string, path ...string) error {
	f.record("DeleteListContext", ctx, value, path...)
	return f.err
}

func (f *fakeConfig) ShowContext(ctx context.Context, path ...string) (gouci.Config, error) {
	f.record("ShowContext", ctx, "", path...)
	return f.showConfig, f.showErr
}

func (f *fakeConfig) GetContext(ctx context.Context, path ...string) ([]string, error) {
	f.record("GetContext", ctx, "", path...)
	if f.getErr != nil {
		return nil, f.getErr
	}

	return f.getValues, nil
}
