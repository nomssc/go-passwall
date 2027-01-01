package gopasswall

import (
	"context"
	"sync"
)

type callerCall struct {
	command string
	args    []string
	ctx     context.Context
}

// fakeCaller implements Caller and records every invocation.
type fakeCaller struct {
	mu sync.Mutex

	calls []callerCall

	respond  func(ctx context.Context, command string, args []string) (string, error)
	closed   bool
	closeErr error
}

func (f *fakeCaller) Query(command string, arguments []string) (string, error) {
	return f.QueryContext(context.Background(), command, arguments)
}

func (f *fakeCaller) QueryContext(ctx context.Context, command string, arguments []string) (string, error) {
	f.mu.Lock()
	f.calls = append(f.calls, callerCall{
		command: command,
		args:    append([]string(nil), arguments...),
		ctx:     ctx,
	})
	respond := f.respond
	f.mu.Unlock()

	if respond != nil {
		return respond(ctx, command, arguments)
	}

	return "", nil
}

func (f *fakeCaller) Close() error {
	f.closed = true
	return f.closeErr
}

func (f *fakeCaller) lastCall() callerCall {
	f.mu.Lock()
	defer f.mu.Unlock()

	if len(f.calls) == 0 {
		panic("no recorded calls")
	}

	return f.calls[len(f.calls)-1]
}

func (f *fakeCaller) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()

	return len(f.calls)
}
